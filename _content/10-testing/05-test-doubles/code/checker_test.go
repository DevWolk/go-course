package main

import (
	"io"
	"net/http"
	"testing"
	"time"
)

func TestFakeClock(t *testing.T) {
	start := time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)
	clock := &fakeClock{now: start}

	if got := clock.Now(); !got.Equal(start) {
		t.Fatalf("Now() = %v on a clock that starts at %v; want the start time. Return c.now.", got, start)
	}

	if got := clock.Now(); !got.Equal(start) {
		t.Errorf("a second call to Now() = %v, want %v: a fake clock stands still", got, start)
	}

	clock.Advance(90 * time.Second)

	if got, want := clock.Now(), start.Add(90*time.Second); !got.Equal(want) {
		t.Errorf("after Advance(90s), Now() = %v, want %v. Add d to c.now.", got, want)
	}

	clock.Advance(time.Hour)

	if got, want := clock.Now(), start.Add(time.Hour+90*time.Second); !got.Equal(want) {
		t.Errorf("after Advance(90s) and Advance(1h), Now() = %v, want %v", got, want)
	}
}

func TestFakeTransport(t *testing.T) {
	tests := []struct {
		status int
		body   string
	}{
		{status: http.StatusOK, body: "v1.2.0"},
		{status: http.StatusNotFound, body: "no such page"},
		{status: http.StatusNoContent, body: ""},
	}

	for _, tt := range tests {
		transport := &fakeTransport{Status: tt.status, Body: tt.body}
		client := &http.Client{Transport: transport}

		for n := 1; n <= 2; n++ {
			resp, err := client.Get("https://example.com/version")
			if err != nil {
				t.Fatalf("client.Get with fakeTransport returned error: %v. "+
					"RoundTrip should return an *http.Response and a nil error.", err)
			}

			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()

			if err != nil {
				t.Fatalf("reading the response body: %v", err)
			}

			if resp.StatusCode != tt.status {
				t.Errorf("fakeTransport{Status: %d}: response StatusCode = %d, want %d", tt.status, resp.StatusCode, tt.status)
			}

			if string(body) != tt.body {
				t.Errorf("fakeTransport{Body: %q}: response body = %q, want %q. "+
					"Use io.NopCloser(strings.NewReader(f.Body)).", tt.body, body, tt.body)
			}

			if transport.Requests != n {
				t.Errorf("after %d requests, Requests = %d, want %d", n, transport.Requests, n)
			}
		}
	}
}
