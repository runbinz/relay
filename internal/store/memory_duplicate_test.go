package store

import (
	"errors"
	"testing"

	"relay/internal/job"
)

func TestMemoryStoreConcurrentDuplicateCreate(t *testing.T) {
	s := NewMemoryStore()
	type result struct {
		jobType string
		err     error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for _, jobType := range []string{"email", "report"} {
		go func() {
			<-start
			err := s.Create(job.Job{ID: "shared", Type: jobType})
			results <- result{jobType, err}
		}()
	}
	close(start)

	first, second := <-results, <-results
	if first.err != nil {
		first, second = second, first
	}
	if first.err != nil || !errors.Is(second.err, ErrAlreadyExists) {
		t.Fatalf("Create errors = (%v, %v), want one success and one ErrAlreadyExists", first.err, second.err)
	}
	got, err := s.Get("shared")
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != first.jobType {
		t.Errorf("stored type = %q, want successful caller's type %q", got.Type, first.jobType)
	}
}
