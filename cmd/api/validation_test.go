package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"relay/internal/store"
)

func TestRequiredJobFields(t *testing.T) {
	for _, tc := range []struct{ name, body, message string }{
		{"missing type", `{}`, "type is required"},
		{"null type", `{"type":null,"payload":{}}`, "type is required"},
		{"empty type", `{"type":"","payload":{}}`, "type is required"},
		{"blank type", `{"type":"   ","payload":{}}`, "type is required"},
		{"missing payload", `{"type":"send_email"}`, "payload is required"},
		{"null payload", `{"type":"send_email","payload":null}`, "payload is required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store.NewMemoryStore()
			rec := httptest.NewRecorder()
			newHandler(s).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(tc.body)))
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body) != 1 || body["error"] != tc.message {
				t.Errorf("body = %s, want JSON error %q", rec.Body.String(), tc.message)
			}
			if got := len(s.List()); got != 0 {
				t.Errorf("stored %d jobs, want zero", got)
			}
		})
	}
}
