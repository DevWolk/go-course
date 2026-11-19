package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// serve sends one request to mux and returns the response and the body.
func serve(t *testing.T, mux http.Handler, method, path string) (*http.Response, string) {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec.Result(), rec.Body.String()
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		method, path string
		wantStatus   int
		wantBody     string // checked when not empty
		wantAllow    string // checked when not empty
		hint         string
	}{
		{
			method: "GET", path: "/items", wantStatus: 200, wantBody: "1 apple\n2 pear\n3 plum\n",
			hint: `register "GET /items" for s.list`,
		},
		{
			method: "GET", path: "/items/2", wantStatus: 200, wantBody: "2 pear\n",
			hint: `register "GET /items/{id}" for s.get, and read the ID in s.get with r.PathValue("id")`,
		},
		{
			method: "GET", path: "/items/latest", wantStatus: 200, wantBody: "3 plum\n",
			hint: `register "GET /items/latest" for s.newest; it is more specific than "GET /items/{id}", so it wins`,
		},
		{
			method: "HEAD", path: "/items/2", wantStatus: 200,
			hint: "a GET pattern also matches HEAD requests",
		},
		{
			method: "GET", path: "/items/9", wantStatus: 404, wantBody: "no item 9\n",
			hint: `s.get should answer 404 for an unknown ID; read the ID with r.PathValue("id")`,
		},
		{
			method: "POST", path: "/items/2", wantStatus: 405, wantAllow: "DELETE, GET, HEAD",
			hint: `the path matches, but no pattern accepts POST; register "GET /items/{id}" and "DELETE /items/{id}", and ServeMux answers 405 with an Allow header`,
		},
		{
			method: "GET", path: "/items/2/extra", wantStatus: 404,
			hint: "{id} matches exactly one path segment",
		},
		{
			method: "GET", path: "/files/docs/readme.txt", wantStatus: 200, wantBody: "file docs/readme.txt\n",
			hint: `register "GET /files/{path...}" for file; a wildcard ending in ... matches the rest of the path`,
		},
		{
			method: "GET", path: "/nothing", wantStatus: 404,
			hint: "no pattern matches this path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			res, body := serve(t, newStore().routes(), tt.method, tt.path)

			var problems []string

			if res.StatusCode != tt.wantStatus {
				problems = append(problems, fmt.Sprintf("status %d; want %d", res.StatusCode, tt.wantStatus))
			}

			if tt.wantBody != "" && body != tt.wantBody {
				problems = append(problems, fmt.Sprintf("body %q; want %q", body, tt.wantBody))
			}

			if got := res.Header.Get("Allow"); tt.wantAllow != "" && got != tt.wantAllow {
				problems = append(problems, fmt.Sprintf("Allow header %q; want %q", got, tt.wantAllow))
			}

			if len(problems) > 0 {
				t.Errorf("%s %s: %s. Hint: %s", tt.method, tt.path, strings.Join(problems, "; "), tt.hint)
			}
		})
	}
}

func TestDeleteThenGet(t *testing.T) {
	mux := newStore().routes()

	res, body := serve(t, mux, "DELETE", "/items/2")
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf(`DELETE /items/2: status %d, body %q; want 204. Register "DELETE /items/{id}" for s.remove.`, res.StatusCode, body)
	}

	res, body = serve(t, mux, "GET", "/items/2")
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("GET /items/2 after DELETE: status %d, body %q; want 404", res.StatusCode, body)
	}

	res, body = serve(t, mux, "DELETE", "/items/2")
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("DELETE /items/2 twice: status %d, body %q; want 404 the second time", res.StatusCode, body)
	}
}
