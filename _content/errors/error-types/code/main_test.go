package main

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestOnlyPointerIsError(t *testing.T) {
	if reflect.TypeFor[StatusError]().Implements(reflect.TypeFor[error]()) {
		t.Error("the value type StatusError implements error. " +
			"Declare Error with a pointer receiver, func (e *StatusError) Error() string, " +
			"so that only *StatusError does and callers have one type to look for.")
	}
}

func TestGetFailure(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantStatus int
	}{
		{name: "404", url: "https://example.com/old", wantStatus: 404},
		{name: "429", url: "https://example.com/busy", wantStatus: 429},
		{name: "500", url: "https://example.com/broken", wantStatus: 500},
		{name: "503", url: "https://example.com/offline", wantStatus: 503},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := get(tt.url)

			se, ok := errors.AsType[*StatusError](err)
			if !ok {
				t.Fatalf("get(%q) returned a %T; want a *StatusError, "+
					"so that errors.AsType[*StatusError](err) finds it", tt.url, err)
			}

			if se.URL != tt.url || se.Status != tt.wantStatus {
				t.Errorf("get(%q) returned %+v; want URL %q and Status %d", tt.url, *se, tt.url, tt.wantStatus)
			}
		})
	}
}

func TestGetSuccess(t *testing.T) {
	if err := get("https://example.com/"); err != nil {
		t.Errorf("get on a page that answers 200 returned %#v; want nil. "+
			"Return a literal nil, not a nil *StatusError.", err)
	}
}

func TestRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "no error", err: nil, want: false},
		{name: "429 Too Many Requests", err: status(429), want: true},
		{name: "500 Internal Server Error", err: status(500), want: true},
		{name: "503 Service Unavailable", err: status(503), want: true},
		{name: "400 Bad Request", err: status(400), want: false},
		{name: "404 Not Found", err: status(404), want: false},
		{name: "431 Request Header Fields Too Large", err: status(431), want: false},
		{name: "503 wrapped", err: fmt.Errorf("sync feed: %w", status(503)), want: true},
		{name: "429 wrapped twice", err: fmt.Errorf("sync: %w", fmt.Errorf("feed: %w", status(429))), want: true},
		{name: "404 wrapped", err: fmt.Errorf("sync feed: %w", status(404)), want: false},
		{name: "error without a status", err: errors.New("connection refused"), want: false},
		{name: "status only in the text", err: errors.New("https://example.com/: HTTP 503"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Retryable(tt.err); got != tt.want {
				t.Errorf("Retryable(%v) = %v; want %v", tt.err, got, tt.want)
			}
		})
	}
}

// status returns a *StatusError for https://example.com/ with the given code.
// Its result type is error so that the starting code, whose StatusError has a
// value receiver, passes go vet's %w check.
func status(code int) error {
	return &StatusError{URL: "https://example.com/", Status: code}
}
