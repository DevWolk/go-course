package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
)

// requireKey returns middleware that lets a request through only when its
// X-API-Key header equals key. Any other request gets 401 Unauthorized and
// never reaches next.
func requireKey(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// TODO: answer 401 and return when the key is missing or wrong.
			next.ServeHTTP(w, r)
		})
	}
}

// statusRecorder is a ResponseWriter that remembers the status code.
type statusRecorder struct {
	http.ResponseWriter // Header comes from the embedded writer
	status              int
	sent                bool // the client has the status; later codes change nothing
}

func (s *statusRecorder) WriteHeader(code int) {
	// TODO: remember the first code from 200 up, then pass every code on to
	// the embedded ResponseWriter.
}

// Write sends status 200 when the handler has not called WriteHeader.
func (s *statusRecorder) Write(b []byte) (int, error) {
	s.sent = true
	return s.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the wrapped writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// logRequests returns middleware that logs "METHOD PATH STATUS" for every
// request after the handler has finished.
func logRequests(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w} // TODO: what is the status if the handler never calls WriteHeader?
			next.ServeHTTP(rec, r)
			logger.Printf("%s %s %d", r.Method, r.URL.Path, rec.status)
		})
	}
}

// chain wraps h in the middleware so that the first one runs first:
// chain(h, a, b) is a(b(h)).
func chain(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	// TODO: wrap h, starting with the last middleware.
	return h
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "hello")
	})

	logger := log.New(os.Stdout, "log: ", 0)
	h := chain(mux, logRequests(logger), requireKey("secret"))

	for _, req := range []struct{ path, key string }{
		{"/hello", "secret"},
		{"/hello", "wrong"},
		{"/missing", "secret"},
	} {
		r := httptest.NewRequest(http.MethodGet, req.path, nil)
		r.Header.Set("X-API-Key", req.key)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		fmt.Printf("GET %s with key %q: %d\n", req.path, req.key, rec.Result().StatusCode)
	}
}
