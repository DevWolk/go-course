package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"
)

// greet answers "hello, NAME" and refuses a request without a name.
func greet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "hello, %s\n", name)
}

// late sets a header after the body has started. The client never sees it.
func late(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "body first")
	w.Header().Set("X-Late", "yes")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("== ResponseRecorder: call the handler directly")

	for _, target := range []string{"/greet?name=Ann", "/greet"} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rec := httptest.NewRecorder()

		greet(rec, req)

		res := rec.Result()
		fmt.Printf("%-16s %d %q %q\n", target, res.StatusCode, res.Header.Get("Content-Type"), rec.Body.String())
	}

	rec := httptest.NewRecorder()
	late(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Printf("late: rec.Header() has X-Late=%q, rec.Result().Header has X-Late=%q\n",
		rec.Header().Get("X-Late"), rec.Result().Header.Get("X-Late"))

	fmt.Println("== Server: a real listener on 127.0.0.1")

	mux := http.NewServeMux()
	mux.HandleFunc("/greet", greet)
	mux.HandleFunc("/late", late)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	fmt.Println("listening on", srv.URL)

	client := srv.Client()
	client.Timeout = 5 * time.Second

	for _, path := range []string{"/greet?name=Bob", "/late"} {
		resp, err := client.Get(srv.URL + path)
		if err != nil {
			return err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			return err
		}

		fmt.Printf("%-16s %d X-Late=%q %q\n", path, resp.StatusCode, resp.Header.Get("X-Late"), body)
	}

	return nil
}
