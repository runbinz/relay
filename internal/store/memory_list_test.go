package store

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"relay/internal/job"
)

// This assertion keeps existing tests runnable before List is implemented.
func listJobs(t *testing.T, s *MemoryStore) []job.Job {
	t.Helper()
	lister, ok := any(s).(interface{ List() []job.Job })
	if !ok {
		t.Fatal("implement (*MemoryStore).List() []job.Job for ticket 005")
	}
	return lister.List()
}

func TestMemoryStoreListEmpty(t *testing.T) {
	if got := listJobs(t, NewMemoryStore()); got == nil || len(got) != 0 {
		t.Fatalf("List() = %#v, want non-nil empty slice", got)
	}
}

func TestMemoryStoreListOrderingAndFields(t *testing.T) {
	s := NewMemoryStore()
	now := time.Date(2026, time.November, 7, 12, 0, 0, 0, time.UTC)
	want := []job.Job{
		{ID: "z-old", Type: "email", Payload: json.RawMessage(`{"n":1}`), Status: job.StatusQueued, CreatedAt: now, UpdatedAt: now.Add(time.Hour)},
		{ID: "a-tie", Type: "report", Payload: json.RawMessage(`{"n":2}`), Status: job.StatusRunning, CreatedAt: now.Add(time.Second), UpdatedAt: now.Add(2 * time.Hour)},
		{ID: "b-tie", Type: "cleanup", Payload: json.RawMessage(`{"n":3}`), Status: job.StatusFailed, CreatedAt: now.Add(time.Second), UpdatedAt: now},
	}
	for _, i := range []int{2, 0, 1} {
		if err := s.Create(want[i]); err != nil {
			t.Fatal(err)
		}
	}
	for range 20 {
		if got := listJobs(t, s); !reflect.DeepEqual(got, want) {
			t.Fatalf("List() = %#v, want %#v", got, want)
		}
	}
}

func TestMemoryStoreListCopiesResults(t *testing.T) {
	s := NewMemoryStore()
	want := job.Job{ID: "original", Type: "email", Payload: json.RawMessage(`{"n":1}`), Status: job.StatusQueued}
	if err := s.Create(want); err != nil {
		t.Fatal(err)
	}
	first := listJobs(t, s)
	if len(first) != 1 {
		t.Fatalf("len(List()) = %d, want 1", len(first))
	}
	first[0].Payload[5] = '9'
	first[0].Type = "changed"
	first[0] = job.Job{ID: "replacement"}
	got, err := s.Get(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get() after mutation = %#v, want %#v", got, want)
	}
	if got := listJobs(t, s); !reflect.DeepEqual(got, []job.Job{want}) {
		t.Errorf("List() after mutation = %#v", got)
	}
}

func TestMemoryStoreListConcurrentAccess(t *testing.T) {
	s := NewMemoryStore()
	listJobs(t, s) // Fail on the test goroutine before starting concurrent work.
	var wg sync.WaitGroup
	start := make(chan struct{})
	for worker := range 4 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for i := range 40 {
				j := job.Job{ID: fmt.Sprintf("job-%d-%02d", worker, i), Payload: json.RawMessage(`{"n":1}`), Status: job.StatusQueued}
				if err := s.Create(j); err != nil {
					t.Error(err)
					return
				}
				if _, err := s.Get(j.ID); err != nil {
					t.Error(err)
					return
				}
				snapshot := listJobs(t, s)
				for k := 1; k < len(snapshot); k++ {
					if snapshot[k-1].ID >= snapshot[k].ID {
						t.Errorf("snapshot IDs out of order or duplicated")
						return
					}
				}
				// Mutating a returned payload must remain safe alongside other readers.
				if len(snapshot) > 0 {
					snapshot[0].Payload[5] = '9'
				}
			}
		}(worker)
	}
	close(start)
	wg.Wait()
	got := listJobs(t, s)
	if len(got) != 160 {
		t.Fatalf("len(List()) = %d, want 160", len(got))
	}
	for _, j := range got {
		if string(j.Payload) != `{"n":1}` {
			t.Errorf("stored payload mutated: %s", j.Payload)
		}
	}
}
