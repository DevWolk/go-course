package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newClient returns the test server's client with a timeout of its own,
// which keeps a broken test from hanging.
func newClient(srv *httptest.Server) *http.Client {
	client := srv.Client()
	client.Timeout = 3 * time.Second

	return client
}

func TestFetchUser(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/7", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `{"id": 7, "name": "Ann"}`)
	})
	mux.HandleFunc("GET /users/8", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"id": 8, "name": "this is an error page"}`, http.StatusInternalServerError)
	})
	mux.HandleFunc("GET /users/9", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `{"id": 9, "name": `)
	})

	srv := httptest.NewTestServer(t, mux)
	client := newClient(srv) // sets srv.URL

	tests := []struct {
		name       string
		id         int
		want       User
		wantStatus int  // when not 0, the error must be a *StatusError with this code
		wantErr    bool // any error
		hint       string
	}{
		{name: "found", id: 7, want: User{ID: 7, Name: "Ann"}},
		{
			name: "not found", id: 404, wantStatus: http.StatusNotFound, wantErr: true,
			hint: "a 404 is not an error for http.Client; check resp.StatusCode and return &StatusError{...}",
		},
		{
			name: "server error with a JSON body", id: 8, wantStatus: http.StatusInternalServerError, wantErr: true,
			hint: "check resp.StatusCode before you decode the body; an error page can look like valid JSON",
		},
		{name: "broken JSON", id: 9, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			got, err := FetchUser(ctx, client, srv.URL, tt.id)
			call := fmt.Sprintf("FetchUser(ctx, client, srv.URL, %d)", tt.id)

			switch {
			case !tt.wantErr && err != nil:
				t.Fatalf("%s returned error %q; want %+v", call, err, tt.want)
			case tt.wantErr && err == nil:
				t.Fatalf("%s returned %+v and no error; want an error. Hint: %s", call, got, tt.hint)
			case !tt.wantErr && got != tt.want:
				t.Errorf("%s = %+v; want %+v", call, got, tt.want)
			}

			if tt.wantStatus != 0 {
				se, ok := errors.AsType[*StatusError](err)
				if !ok {
					t.Fatalf("%s returned %q; errors.AsType does not find a *StatusError. Hint: %s", call, err, tt.hint)
				}

				if se.Code != tt.wantStatus {
					t.Errorf("%s returned a StatusError with Code %d; want %d", call, se.Code, tt.wantStatus)
				}
			}
		})
	}
}

func TestFetchUserStopsWithContext(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done(): // the client went away
		case <-release: // the test is over
		}
	}))
	t.Cleanup(func() { close(release) }) // runs before the server's own cleanup closes it

	client := newClient(srv) // sets srv.URL

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := FetchUser(ctx, client, srv.URL, 1)
	took := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("FetchUser against a server that never answers returned %v; want an error that matches context.DeadlineExceeded", err)
	}

	if took > time.Second {
		t.Errorf("FetchUser took %v although ctx expired after 50ms; the request does not use ctx. "+
			"Build it with http.NewRequestWithContext and send it with client.Do.", took.Round(time.Millisecond))
	}
}

// fakeTransport answers every request with a fixed response, without a
// network, and records whether the body was closed.
type fakeTransport struct {
	status int
	body   string
	closed atomic.Bool
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: f.status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       &trackedBody{Reader: strings.NewReader(f.body), closed: &f.closed},
		Request:    req,
	}, nil
}

type trackedBody struct {
	io.Reader
	closed *atomic.Bool
}

func (b *trackedBody) Close() error {
	b.closed.Store(true)
	return nil
}

func TestFetchUserClosesBody(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{name: "200", status: http.StatusOK, body: `{"id": 1, "name": "Ann"}`},
		{name: "404", status: http.StatusNotFound, body: `not found`},
		{name: "broken JSON", status: http.StatusOK, body: `{"id": `},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := &fakeTransport{status: tt.status, body: tt.body}
			client := &http.Client{Transport: ft, Timeout: 3 * time.Second}

			_, _ = FetchUser(t.Context(), client, "http://users.test", 1)

			if !ft.closed.Load() {
				t.Errorf("after a %d response with body %q, resp.Body was not closed; add defer resp.Body.Close() right after the error check",
					tt.status, tt.body)
			}
		})
	}
}

func TestFetchUserLimitsBody(t *testing.T) {
	// Valid JSON, but only after 2 MiB of spaces.
	ft := &fakeTransport{status: http.StatusOK, body: strings.Repeat(" ", 2<<20) + `{"id": 1, "name": "Ann"}`}
	client := &http.Client{Transport: ft, Timeout: 3 * time.Second}

	u, err := FetchUser(t.Context(), client, "http://users.test", 1)
	if err == nil {
		t.Errorf("FetchUser read a body of more than 2 MiB and returned %+v; read at most maxResponse bytes, for example with io.LimitReader", u)
	}
}
