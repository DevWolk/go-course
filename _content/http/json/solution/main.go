package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
		status := http.StatusBadRequest

		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			status = http.StatusRequestEntityTooLarge
		}

		writeError(w, status, err.Error())

		return
	}

	if strings.TrimSpace(in.Title) == "" {
		writeError(w, http.StatusUnprocessableEntity, "title must not be blank")
		return
	}

	s.mu.Lock()
	t := Todo{ID: s.next, Title: strings.TrimSpace(in.Title)}
	s.todos[t.ID] = t
	s.next++
	s.mu.Unlock()

	w.Header().Set("Location", fmt.Sprintf("/todos/%d", t.ID))
	writeJSON(w, http.StatusCreated, t)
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
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return err
	}

	// A second Decode must hit the end of the body. It can also fail because
	// the body is too large, so keep its error.
	switch err := dec.Decode(new(any)); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return fmt.Errorf("after the JSON value: %w", err)
	default:
		return errors.New("body must hold a single JSON value")
	}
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
