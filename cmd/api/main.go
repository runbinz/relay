package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"relay/internal/job"
	"relay/internal/store"
	"strings"
	"time"
)

type createJobRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func newID() (string, error) {
	bytes := make([]byte, 16)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func main() {
	memoryStore := store.NewMemoryStore()
	// create a new server
	server := &http.Server{
		Addr:    ":8080",
		Handler: newHandler(memoryStore),
	}

	log.Println("server listening on http://localhost:8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func writeJSONError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("encoding error response: %v", err)
	}
}

// construct and return the router
// this isolates the router when you call it for testing purposes
func newHandler(s *store.MemoryStore) http.Handler {
	mux := http.NewServeMux()

	// performs behavior for matched request and writes response
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, err := w.Write([]byte(`{"status":"ok"}`))
		if err != nil {
			log.Printf("writing response: %v", err)
		}
	})

	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		var request createJobRequest

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeJSONError(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(request.Type) == "" {
			writeJSONError(w, "type is required", http.StatusBadRequest)
			return
		}

		if request.Payload == nil || string(request.Payload) == "null" {
			writeJSONError(w, "payload is required", http.StatusBadRequest)
			return
		}

		id, err := newID()
		if err != nil {
			writeJSONError(w, "could not generate job ID", http.StatusInternalServerError)
			return
		}

		now := time.Now()

		createdJob := job.Job{
			ID:        id,
			Type:      request.Type,
			Payload:   request.Payload,
			Status:    job.StatusQueued,
			CreatedAt: now,
			UpdatedAt: now,
		}

		if err := s.Create(createdJob); err != nil {
			writeJSONError(w, "could not store job", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(createdJob); err != nil {
			log.Printf("encoding created job: %v", err)
		}
	})

	mux.HandleFunc("GET /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		found, err := s.Get(id)

		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSONError(w, "job not found", http.StatusNotFound)
				return
			}
			writeJSONError(w, "could not retrieve job", http.StatusInternalServerError)
			return
		}

		// writing to header occurs before encoding
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(found); err != nil {
			log.Printf("encoding found job: %v", err)
		}
	})

	mux.HandleFunc("GET /jobs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		jobs := s.List()
		err := json.NewEncoder(w).Encode(jobs)

		if err != nil {
			log.Printf("encoding jobs error: %v", err)
		}
	})

	return mux
}
