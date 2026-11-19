package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

// Store looks up reports. Its method takes ctx as the first parameter; the
// struct holds no context.
type Store struct {
	delay time.Duration // how long a lookup takes
}

// Report pretends to run a slow query.
func (s *Store) Report(ctx context.Context, id string) (string, error) {
	timer := time.NewTimer(s.delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return "report " + id, nil
	case <-ctx.Done():
		return "", fmt.Errorf("report %s: %w", id, ctx.Err())
	}
}

// reportHandler passes the request's context down to the store. The server
// cancels that context when the client goes away.
func reportHandler(store *Store, failures chan<- error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		report, err := store.Report(r.Context(), r.URL.Query().Get("id"))
		if err != nil {
			failures <- err
			return
		}

		fmt.Fprintln(w, report)
	}
}

func main() {
	failures := make(chan error, 1)
	srv := httptest.NewServer(reportHandler(&Store{delay: 5 * time.Second}, failures))
	defer srv.Close()

	// The client waits 50 ms for an answer that takes 5 s.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"?id=7", nil)
	if err != nil {
		fmt.Println("new request:", err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		resp.Body.Close()
	}

	fmt.Println("client: deadline exceeded:", errors.Is(err, context.DeadlineExceeded))

	select {
	case err := <-failures:
		fmt.Println("server:", err)
	case <-time.After(2 * time.Second):
		fmt.Println("server: still working 2 s after the client gave up")
	}
}
