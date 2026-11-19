package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Clock tells the time. The program passes a clock whose Now calls time.Now;
// tests pass a fake.
type Clock interface {
	Now() time.Time
}

// Feed fetches URL and keeps the body for TTL, so calls within TTL do not
// send new requests.
type Feed struct {
	URL    string
	Client *http.Client
	Clock  Clock
	TTL    time.Duration

	body    string
	fetched time.Time
	cached  bool
}

// Get returns the body of URL. It sends a request only when it has no body
// yet or the body it has is TTL old or older.
func (f *Feed) Get(ctx context.Context) (string, error) {
	now := f.Clock.Now()
	if f.cached && now.Sub(f.fetched) < f.TTL {
		return f.body, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return "", err
	}

	resp, err := f.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get %s: HTTP %d", f.URL, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", f.URL, err)
	}

	f.body, f.fetched, f.cached = string(data), now, true

	return f.body, nil
}

// The test doubles below would normally live in main_test.go.

// fakeClock is a Clock that stands still until Advance moves it.
type fakeClock struct {
	now time.Time
}

// Now returns the clock's current time.
func (c *fakeClock) Now() time.Time {
	return c.now
}

// Advance moves the clock forward by d.
func (c *fakeClock) Advance(d time.Duration) {
	c.now = c.now.Add(d)
}

// fakeTransport is an http.RoundTripper that answers every request itself,
// without a network: with status code Status and body Body. It counts the
// requests in Requests.
type fakeTransport struct {
	Status   int
	Body     string
	Requests int
}

// RoundTrip answers req.
func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	f.Requests++

	return &http.Response{
		StatusCode: f.Status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(f.Body)),
		Request:    req,
	}, nil
}

func main() {
	clock := &fakeClock{now: time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)}
	transport := &fakeTransport{Status: http.StatusOK, Body: "v1.2.0"}
	feed := &Feed{
		URL:    "https://example.com/version",
		Client: &http.Client{Transport: transport},
		Clock:  clock,
		TTL:    time.Minute,
	}

	for _, step := range []time.Duration{0, 30 * time.Second, 30 * time.Second} {
		clock.Advance(step)
		body, err := feed.Get(context.Background())
		fmt.Printf("%s %q %v, requests so far: %d\n", clock.Now().Format(time.TimeOnly), body, err, transport.Requests)
	}
}
