package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(t *testing.T, s *server, body string) (*http.Response, string) {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/todos", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)

	return rec.Result(), rec.Body.String()
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		hint       string
	}{
		{
			name: "valid", body: `{"title": "buy milk"}`, wantStatus: http.StatusCreated,
			hint: "a successful create answers 201 Created",
		},
		{
			name: "white space after the object", body: "{\"title\": \"buy milk\"}\n\n", wantStatus: http.StatusCreated,
			hint: "white space after the value is fine; only another value is an error",
		},
		{
			name: "unknown field", body: `{"title": "buy milk", "priority": 1}`, wantStatus: http.StatusBadRequest,
			hint: "call DisallowUnknownFields on the decoder",
		},
		{
			name: "two objects", body: `{"title": "a"} {"title": "b"}`, wantStatus: http.StatusBadRequest,
			hint: "after the first value, Decode again and require io.EOF",
		},
		{
			name: "text after the object", body: `{"title": "a"} please`, wantStatus: http.StatusBadRequest,
			hint: "after the first value, Decode again and require io.EOF",
		},
		{
			name: "brace after the object", body: `{"title": "a"}}`, wantStatus: http.StatusBadRequest,
			hint: "dec.More() is false at a closing brace; Decode again and require io.EOF",
		},
		{
			name: "cut-off JSON", body: `{"title": `, wantStatus: http.StatusBadRequest,
		},
		{
			name: "wrong type", body: `{"title": 5}`, wantStatus: http.StatusBadRequest,
		},
		{
			name: "empty body", body: ``, wantStatus: http.StatusBadRequest,
		},
		{
			name: "too large", body: `{"title": "` + strings.Repeat("x", 2*maxBody) + `"}`, wantStatus: http.StatusRequestEntityTooLarge,
			hint: "wrap r.Body with http.MaxBytesReader(w, r.Body, maxBody), then find *http.MaxBytesError with errors.AsType",
		},
		{
			name: "too large because of white space", body: `{"title": "a"}` + strings.Repeat(" ", 2*maxBody), wantStatus: http.StatusRequestEntityTooLarge,
			hint: "the first Decode stops after the object; when the second one fails, return its error wrapped with %w so that errors.AsType still finds the *http.MaxBytesError",
		},
		{
			name: "blank title", body: `{"title": "  "}`, wantStatus: http.StatusUnprocessableEntity,
			hint: "the JSON is fine but the value is not: answer 422",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newServer()
			res, body := post(t, s, tt.body)

			call := fmt.Sprintf("POST /todos with body %.60q", tt.body)

			if res.StatusCode != tt.wantStatus {
				msg := fmt.Sprintf("%s: status %d; want %d", call, res.StatusCode, tt.wantStatus)
				if tt.hint != "" {
					msg += ". Hint: " + tt.hint
				}

				t.Error(msg)
			}

			if ct := res.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("%s: Content-Type %q; want application/json", call, ct)
			}

			if tt.wantStatus == http.StatusCreated {
				checkCreated(t, call, res, body)
				return
			}

			var e struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal([]byte(body), &e); err != nil || e.Error == "" {
				t.Errorf(`%s: body %.80q; want {"error": "..."}. Use writeError.`, call, body)
			}

			if n := len(s.todos); n != 0 {
				t.Errorf("%s: the store holds %d todos afterwards; a refused request must not add one", call, n)
			}
		})
	}
}

func checkCreated(t *testing.T, call string, res *http.Response, body string) {
	t.Helper()

	var got Todo
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("%s: body %q is not a Todo: %v", call, body, err)
	}

	want := Todo{ID: 1, Title: "buy milk"}
	if got != want {
		t.Errorf("%s: body %+v; want %+v", call, got, want)
	}

	if loc := res.Header.Get("Location"); loc != "/todos/1" {
		t.Errorf("%s: Location header %q; want %q. Set it before writeJSON sends the headers.", call, loc, "/todos/1")
	}
}

func TestCreateThenGet(t *testing.T) {
	s := newServer()

	if res, body := post(t, s, `{"title": "buy milk"}`); res.StatusCode != http.StatusCreated {
		t.Fatalf(`POST /todos {"title": "buy milk"}: status %d, body %q; want 201`, res.StatusCode, body)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/todos/1", nil)
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"buy milk"`) {
		t.Errorf("GET /todos/1 after the create: status %d, body %q; want 200 and the todo", rec.Code, rec.Body.String())
	}
}
