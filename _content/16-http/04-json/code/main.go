package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
)

// maxBody is the largest request body the API accepts, in bytes.
const maxBody = 1 << 10

// Todo is one entry of the list.
type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// createRequest is the body of POST /todos.
type createRequest struct {
	Title string `json:"title"`
}

type server struct {
	mu    sync.Mutex
	todos map[int]Todo
	next  int
}

func newServer() *server {
	return &server{todos: map[int]Todo{}, next: 1}
}

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", s.create)
	mux.HandleFunc("GET /todos/{id}", s.get)

	return mux
}

// create adds a todo.
//
//	201 Created and the new todo, with a Location header such as /todos/1
//	400 Bad Request when the body is not one valid JSON object of createRequest
//	413 Request Entity Too Large when the body is over maxBody bytes
//	422 Unprocessable Entity when the title is blank
//
// Every error answer is JSON: {"error": "..."}.
func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in createRequest
	if err := decodeJSON(w, r, &in); err != nil {
		// TODO: answer 413 when the body was too large.
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// TODO: answer 422 when the title is blank.

	s.mu.Lock()
	t := Todo{ID: s.next, Title: strings.TrimSpace(in.Title)}
	s.todos[t.ID] = t
	s.next++
	s.mu.Unlock()

	// TODO: answer 201 Created with a Location header.
	writeJSON(w, http.StatusOK, t)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a number")
		return
	}

	s.mu.Lock()
	t, ok := s.todos[id]
	s.mu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("no todo %d", id))
		return
	}

	writeJSON(w, http.StatusOK, t)
}

// decodeJSON reads exactly one JSON value from the request body into dst.
// It refuses bodies over maxBody bytes, object fields that dst does not
// have, and anything but white space after the value.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	// TODO: limit the body, refuse unknown fields and trailing data.
	return json.NewDecoder(r.Body).Decode(dst)
}

// writeJSON answers with status and v encoded as JSON.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the status is sent; a failed write cannot be reported
}

// writeError answers with status and {"error": msg}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func main() {
	mux := newServer().routes()

	for _, body := range []string{
		`{"title": "buy milk"}`,
		`{"title": "call Ann", "priority": 1}`,
		`{"title": "a"} {"title": "b"}`,
		`{"title": "   "}`,
		`{"title": "` + strings.Repeat("long ", 300) + `"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		res := rec.Result()
		fmt.Printf("%d Location=%q %.80s\n", res.StatusCode, res.Header.Get("Location"), strings.TrimSpace(rec.Body.String()))
	}
}
