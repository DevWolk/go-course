package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"
)

// hello is an ordinary function with the handler signature.
func hello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "world"
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "hello, %s\n", name)
}

// counter has a ServeHTTP method, so a *counter is a handler.
// The server runs requests concurrently, so the count needs a mutex.
type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	c.mu.Lock()
	c.n++
	n := c.n
	c.mu.Unlock()

	fmt.Fprintf(w, "request number %d\n", n)
}

// teapot sets a header and a status code before it writes the body.
func teapot(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("X-Brew", "refused")
	w.WriteHeader(http.StatusTeapot)
	fmt.Fprintln(w, "I'm a teapot")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)                 // a function
	mux.Handle("/count", &counter{})                // a value with a ServeHTTP method
	mux.Handle("/teapot", http.HandlerFunc(teapot)) // a function converted to a Handler

	// httptest.NewServer starts a real server on 127.0.0.1 with a free port.
	// The next lesson covers it; here it lets the program end on its own.
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}

	for _, path := range []string{"/hello", "/hello?name=gopher", "/count", "/count", "/teapot", "/missing"} {
		resp, err := client.Get(srv.URL + path)
		if err != nil {
			return err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			return err
		}

		fmt.Printf("GET %-19s %d  X-Brew=%q  %s", path, resp.StatusCode, resp.Header.Get("X-Brew"), body)
	}

	return nil
}
