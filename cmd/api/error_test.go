package main

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"relay/internal/store"
)

func TestJobErrorResponses(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		status  int
		message string
	}{
		{"malformed_create_body", http.MethodPost, "/jobs", `{"type":`, http.StatusBadRequest, "invalid JSON"},
		{"empty_create_body", http.MethodPost, "/jobs", "", http.StatusBadRequest, "invalid JSON"},
		{"missing_job", http.MethodGet, "/jobs/missing", "", http.StatusNotFound, "job not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newHandler(store.NewMemoryStore())
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			contentType := rec.Header().Get("Content-Type")
			mediaType, _, err := mime.ParseMediaType(contentType)
			if err != nil || mediaType != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", contentType)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON error object %q: %v", rec.Body.String(), err)
			}
			if len(body) != 1 || body["error"] != tt.message {
				t.Errorf("body = %v, want only error = %q", body, tt.message)
			}
		})
	}
}

func TestMuxErrorResponses(t *testing.T) {
	handler := newHandler(store.NewMemoryStore())

	t.Run("unknown_path", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/unknown", nil))
		if rec.Code != http.StatusNotFound || rec.Body.String() != "404 page not found\n" {
			t.Errorf("response = %d %q, want default mux 404", rec.Code, rec.Body.String())
		}
	})

	t.Run("unsupported_method", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/jobs", nil))
		if rec.Code != http.StatusMethodNotAllowed || rec.Body.String() != "Method Not Allowed\n" {
			t.Errorf("response = %d %q, want default mux 405", rec.Code, rec.Body.String())
		}
		allow := strings.Fields(strings.ReplaceAll(rec.Header().Get("Allow"), ",", " "))
		slices.Sort(allow)
		want := []string{http.MethodGet, http.MethodHead, http.MethodPost}
		if !slices.Equal(allow, want) {
			t.Errorf("Allow = %q, want methods %v", rec.Header().Get("Allow"), want)
		}
	})
}
