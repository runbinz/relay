package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"relay/internal/job"
	"relay/internal/store"
)

func TestListJobsEndpoint(t *testing.T) {
	now := time.Date(2026, time.November, 7, 12, 0, 0, 0, time.UTC)
	ordered := []job.Job{
		{ID: "z-old", Type: "email", Payload: json.RawMessage(`{"n":1}`), Status: job.StatusQueued, CreatedAt: now, UpdatedAt: now.Add(time.Hour)},
		{ID: "a-tie", Type: "report", Payload: json.RawMessage(`{"n":2}`), Status: job.StatusRunning, CreatedAt: now.Add(time.Second), UpdatedAt: now},
		{ID: "b-tie", Type: "cleanup", Payload: json.RawMessage(`{"n":3}`), Status: job.StatusSucceeded, CreatedAt: now.Add(time.Second), UpdatedAt: now},
	}
	for _, tc := range []struct {
		name string
		jobs []job.Job
	}{
		{name: "empty", jobs: []job.Job{}},
		{name: "ordered complete jobs", jobs: ordered},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store.NewMemoryStore()
			for i := len(tc.jobs) - 1; i >= 0; i-- {
				if err := s.Create(tc.jobs[i]); err != nil {
					t.Fatal(err)
				}
			}
			handler := newHandler(s)
			for range 5 {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/jobs", nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d, want 200; body = %q", rec.Code, rec.Body.String())
				}
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", got)
				}
				var got []job.Job
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode array: %v", err)
				}
				if got == nil {
					t.Fatal("response must be an array, not null")
				}
				if len(got) != len(tc.jobs) {
					t.Fatalf("got %d jobs, want %d", len(got), len(tc.jobs))
				}
				for i := range got {
					assertJobsEquivalent(t, got[i], tc.jobs[i])
				}
			}
		})
	}
}
