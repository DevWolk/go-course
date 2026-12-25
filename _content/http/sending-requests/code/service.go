package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

// service is the server that API talks to. It keeps notes in memory.
type service struct {
	mu    sync.Mutex
	notes []Note
}

func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", tokenHandler) // in main.go
	mux.HandleFunc("POST /notes", withToken(s.add))
	mux.HandleFunc("GET /notes", withToken(s.find))

	return mux
}

// withToken refuses requests that do not carry the token of tokenHandler.
func withToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Authorization")
		if subtle.ConstantTimeCompare([]byte(got), []byte("Bearer t0ken")) != 1 {
			http.Error(w, "log in first", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func (s *service) add(w http.ResponseWriter, r *http.Request) {
	var n Note
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&n); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	n.ID = len(s.notes) + 1
	s.notes = append(s.notes, n)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(n)
}

func (s *service) find(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("contains")
	found := []Note{}

	s.mu.Lock()
	for _, n := range s.notes {
		if strings.Contains(n.Text, text) {
			found = append(found, n)
		}
	}
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(found)
}
