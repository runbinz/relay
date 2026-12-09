package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"relay/internal/job"
	"relay/internal/store"
)

func TestJobSubmissionWorkflow(t *testing.T) {
	handler := newHandler(store.NewMemoryStore())
	request := func(method, path, body string, wantStatus int, result any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("%s %s returned %d, want %d; body = %s", method, path, rec.Code, wantStatus, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), result); err != nil {
			t.Fatalf("%s %s returned invalid JSON: %v", method, path, err)
		}
	}

	// Submitting the same work twice must create two independently addressable jobs.
	const submission = `{"type":"send_email","payload":{"recipient":"user@example.com"}}`
	created := make(map[string]job.Job)
	for range 2 {
		var j job.Job
		request(http.MethodPost, "/jobs", submission, http.StatusCreated, &j)
		if _, exists := created[j.ID]; j.ID == "" || exists {
			t.Fatalf("POST returned empty or repeated ID %q", j.ID)
		}
		created[j.ID] = j
	}
	for id, want := range created {
		var got job.Job
		request(http.MethodGet, "/jobs/"+url.PathEscape(id), "", http.StatusOK, &got)
		assertJobsEquivalent(t, got, want)
	}

	var listed []job.Job
	request(http.MethodGet, "/jobs", "", http.StatusOK, &listed)
	for _, got := range listed {
		want, ok := created[got.ID]
		if !ok {
			t.Fatalf("list contained unexpected or repeated ID %q", got.ID)
		}
		assertJobsEquivalent(t, got, want)
		delete(created, got.ID)
	}
	if len(created) != 0 {
		t.Errorf("list omitted jobs: %v", created)
	}
}
