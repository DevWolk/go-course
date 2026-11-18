package main

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
)

// store keeps items by ID.
type store struct {
	mu     sync.Mutex
	items  map[string]string
	latest string // ID of the newest item
}

func newStore() *store {
	return &store{items: map[string]string{"1": "apple", "2": "pear", "3": "plum"}, latest: "3"}
}

// routes returns the router for this API:
//
//	GET    /items             every item, one "ID name" line each, by ID
//	GET    /items/latest      the newest item
//	GET    /items/{id}        one item
//	DELETE /items/{id}        remove one item
//	GET    /files/{path...}   echo the rest of the path
func (s *store) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /items", s.list)
	mux.HandleFunc("GET /items/latest", s.newest)
	mux.HandleFunc("GET /items/{id}", s.get)
	mux.HandleFunc("DELETE /items/{id}", s.remove)
	mux.HandleFunc("GET /files/{path...}", file)

	return mux
}

func (s *store) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, id := range slices.Sorted(maps.Keys(s.items)) {
		fmt.Fprintln(w, id, s.items[id])
	}
}

func (s *store) newest(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fmt.Fprintln(w, s.latest, s.items[s.latest])
}

func (s *store) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.Lock()
	name, ok := s.items[id]
	s.mu.Unlock()

	if !ok {
		http.Error(w, "no item "+id, http.StatusNotFound)
		return
	}

	fmt.Fprintln(w, id, name)
}

func (s *store) remove(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		http.Error(w, "no item "+id, http.StatusNotFound)
		return
	}

	delete(s.items, id)
	w.WriteHeader(http.StatusNoContent)
}

func file(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "file", r.PathValue("path"))
}

func main() {
	mux := newStore().routes()

	for _, req := range []struct{ method, path string }{
		{"GET", "/items"},
		{"GET", "/items/2"},
		{"GET", "/items/latest"},
		{"POST", "/items/2"},
		{"DELETE", "/items/2"},
		{"GET", "/items/2"},
		{"GET", "/files/docs/readme.txt"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(req.method, req.path, nil))

		res := rec.Result()
		fmt.Printf("%-6s %-22s %d %q\n", req.method, req.path, res.StatusCode, rec.Body.String())
	}
}
