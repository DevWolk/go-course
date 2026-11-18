package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestFeedKeepsBodyForTTL(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)}
	transport := &fakeTransport{Status: http.StatusOK, Body: "v1.2.0"}
	feed := &Feed{
		URL:    "https://example.com/version",
		Client: &http.Client{Transport: transport},
		Clock:  clock,
		TTL:    time.Minute,
	}

	steps := []struct {
		name         string
		advance      time.Duration
		wantRequests int
	}{
		{name: "first call", advance: 0, wantRequests: 1},
		{name: "30s later", advance: 30 * time.Second, wantRequests: 1},
		{name: "1m after the first call", advance: 30 * time.Second, wantRequests: 2},
		{name: "10s after that", advance: 10 * time.Second, wantRequests: 2},
	}

	for _, s := range steps {
		clock.Advance(s.advance)

		got, err := feed.Get(t.Context())
		if err != nil {
			t.Fatalf("%s: Get() returned error: %v", s.name, err)
		}

		if got != "v1.2.0" {
			t.Errorf("%s: Get() = %q, want %q", s.name, got, "v1.2.0")
		}

		if transport.Requests != s.wantRequests {
			t.Errorf("%s: %d requests sent so far, want %d", s.name, transport.Requests, s.wantRequests)
		}
	}
}

func TestFeedReportsHTTPError(t *testing.T) {
	feed := &Feed{
		URL:    "https://example.com/version",
		Client: &http.Client{Transport: &fakeTransport{Status: http.StatusServiceUnavailable}},
		Clock:  &fakeClock{},
		TTL:    time.Minute,
	}

	_, err := feed.Get(t.Context())
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("Get() with a server that answers 503 returned error %v, want an error that mentions 503", err)
	}
}
