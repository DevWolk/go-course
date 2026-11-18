package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
)

// serve runs srv on ln until ctx is done, then shuts it down. Requests in
// progress get up to grace to finish.
func serve(ctx context.Context, srv *http.Server, ln net.Listener, grace time.Duration) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		return err // Serve failed on its own; ErrServerClosed cannot happen here
	case <-ctx.Done():
	}

	// ctx is already done, so the grace period needs a context of its own.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		// The grace period ran out: close the remaining connections.
		return errors.Join(fmt.Errorf("shutdown: %w", err), srv.Close())
	}

	// Serve returned ErrServerClosed as soon as Shutdown began.
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	started := make(chan struct{}, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}

		select {
		case <-time.After(300 * time.Millisecond):
			fmt.Fprintln(w, "slow work finished")
		case <-r.Context().Done():
			// The client went away; nobody is waiting for the answer.
		}
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Port 0 asks the operating system for any free port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}

	base := "http://" + ln.Addr().String()

	// In a real program this context comes from signal.NotifyContext and
	// ends on Ctrl+C. Here run cancels it once a request is in progress.
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	served := make(chan error, 1)
	go func() { served <- serve(ctx, srv, ln, 2*time.Second) }()

	client := &http.Client{Timeout: 5 * time.Second}

	answer := make(chan string, 1)
	go func() { answer <- get(client, base+"/slow") }()

	<-started
	fmt.Println("a slow request is in progress; stopping the server")
	stop()

	if err := <-served; err != nil {
		return err
	}

	fmt.Println("server stopped")
	fmt.Println("the slow request got:", <-answer)

	resp, err := client.Get(base + "/slow")
	if err == nil {
		resp.Body.Close()
		return errors.New("the server still answers after shutdown")
	}

	fmt.Println("a new request after shutdown fails: the listener is closed")

	return nil
}

// get returns the body of a GET request, or the error as text.
func get(client *http.Client, url string) string {
	resp, err := client.Get(url)
	if err != nil {
		return "error: " + err.Error()
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "error: " + err.Error()
	}

	return fmt.Sprintf("%d %q", resp.StatusCode, body)
}
