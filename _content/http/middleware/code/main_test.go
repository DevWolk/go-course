package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// reached returns a handler that records that it ran and answers 200.
func reached(ran *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*ran = true
		fmt.Fprintln(w, "ok")
	})
}

func TestRequireKey(t *testing.T) {
	tests := []struct {
		name       string
		key        string // "" sends no header
		wantStatus int
		wantRan    bool
	}{
		{name: "right key", key: "secret", wantStatus: http.StatusOK, wantRan: true},
		{name: "wrong key", key: "guess", wantStatus: http.StatusUnauthorized},
		{name: "no key", wantStatus: http.StatusUnauthorized},
		{name: "longer key", key: "secret!", wantStatus: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ran bool

			h := requireKey("secret")(reached(&ran))

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if tt.key != "" {
				req.Header.Set("X-API-Key", tt.key)
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if got := rec.Result().StatusCode; got != tt.wantStatus {
				t.Errorf("X-API-Key %q: status %d; want %d", tt.key, got, tt.wantStatus)
			}

			switch {
			case ran && !tt.wantRan:
				t.Errorf("X-API-Key %q: the wrapped handler ran; return before calling next.ServeHTTP", tt.key)
			case !ran && tt.wantRan:
				t.Errorf("X-API-Key %q: the wrapped handler did not run; call next.ServeHTTP", tt.key)
			}
		})
	}
}

func TestLogRequests(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		handler http.HandlerFunc
		want    int
		hint    string
	}{
		{
			name: "only Write", method: "GET", path: "/a",
			handler: func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "body") },
			want:    http.StatusOK,
			hint:    "a handler that never calls WriteHeader sends 200; start statusRecorder.status at 200",
		},
		{
			name: "nothing written", method: "GET", path: "/b",
			handler: func(http.ResponseWriter, *http.Request) {},
			want:    http.StatusOK,
			hint:    "a handler that writes nothing still sends 200",
		},
		{
			name: "http.Error", method: "GET", path: "/c",
			handler: func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "gone", http.StatusNotFound) },
			want:    http.StatusNotFound,
			hint:    "statusRecorder.WriteHeader must remember the code",
		},
		{
			name: "WriteHeader", method: "DELETE", path: "/d",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
			want:    http.StatusNoContent,
			hint:    "statusRecorder.WriteHeader must remember the code",
		},
		{
			name: "WriteHeader twice", method: "POST", path: "/e",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
				w.WriteHeader(http.StatusInternalServerError)
			},
			want: http.StatusCreated,
			hint: "the client gets only the first code; remember that one and set sent",
		},
		{
			name: "http.Error after the body has started", method: "GET", path: "/f",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintln(w, "half of the page")
				http.Error(w, "broken", http.StatusInternalServerError)
			},
			want: http.StatusOK,
			hint: "Write has already sent 200; when sent is true, leave status alone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			h := logRequests(log.New(&buf, "", 0))(tt.handler)

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil))

			wantLine := fmt.Sprintf("%s %s %d\n", tt.method, tt.path, tt.want)
			if buf.String() != wantLine {
				t.Errorf("logged %q; want %q. Hint: %s", buf.String(), wantLine, tt.hint)
			}

			if got := rec.Result().StatusCode; got != tt.want {
				t.Errorf("the client got status %d; want %d. statusRecorder.WriteHeader must pass the code on to the embedded ResponseWriter.", got, tt.want)
			}
		})
	}
}

// The recorder in httptest takes the 103 for the final status, so this test
// looks only at the log.
func TestLogSkipsEarlyHints(t *testing.T) {
	var buf bytes.Buffer

	h := logRequests(log.New(&buf, "", 0))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		w.WriteHeader(http.StatusNotFound)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/g", nil))

	if want := "GET /g 404\n"; buf.String() != want {
		t.Errorf("a handler that sends 103 Early Hints and then 404 logged %q; want %q. A 1xx code is not the final status: do not set sent for it.", buf.String(), want)
	}
}

func TestChainOrder(t *testing.T) {
	var order []string

	tag := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}

	final := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "handler") })

	h := chain(final, tag("first"), tag("second"), tag("third"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	got := strings.Join(order, " ")
	if want := "first second third handler"; got != want {
		t.Errorf("chain(h, first, second, third) ran %q; want %q. Wrap h starting with the last middleware.", got, want)
	}
}

func TestLogSeesRefusal(t *testing.T) {
	var buf bytes.Buffer

	var ran bool

	h := chain(reached(&ran), logRequests(log.New(&buf, "", 0)), requireKey("secret"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/private", nil))

	if want := "GET /private 401\n"; buf.String() != want {
		t.Errorf("chain(h, logRequests, requireKey) with no key logged %q; want %q. "+
			"logRequests is outside requireKey, so it should see the 401.", buf.String(), want)
	}
}
