package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The tests run in parallel, so a racer that hangs fails them all within
// two seconds instead of one after another.

func TestRacer(t *testing.T) {
	t.Parallel()

	t.Run("the fast server wins when it is the second URL", func(t *testing.T) {
		t.Parallel()

		slow, fast := newStalledServer(t), newFastServer(t)

		winner, err := race(t, func() (string, error) { return Racer(slow.URL, fast.URL) })

		if err != nil {
			t.Fatalf("Racer(slow, fast) returned the error %q; want the fast URL and no error", err)
		}

		if winner != fast.URL {
			t.Errorf("Racer(slow, fast) = %q; want the fast URL %q", winner, fast.URL)
		}
	})

	t.Run("the fast server wins when it is the first URL", func(t *testing.T) {
		t.Parallel()

		fast, slow := newFastServer(t), newStalledServer(t)

		winner, err := race(t, func() (string, error) { return Racer(fast.URL, slow.URL) })

		if err != nil {
			t.Fatalf("Racer(fast, slow) returned the error %q; want the fast URL and no error", err)
		}

		if winner != fast.URL {
			t.Errorf("Racer(fast, slow) = %q; want the fast URL %q", winner, fast.URL)
		}
	})
}

func TestConfigurableRacer(t *testing.T) {
	t.Parallel()

	t.Run("returns an error when neither server answers in time", func(t *testing.T) {
		t.Parallel()

		a, b := newStalledServer(t), newStalledServer(t)

		winner, err := race(t, func() (string, error) { return ConfigurableRacer(a.URL, b.URL, 20*time.Millisecond) })

		if err == nil {
			t.Errorf("ConfigurableRacer(a, b, 20ms) = %q, nil; want an error, since neither server answers", winner)
		}
	})
}

func TestFailedRequest(t *testing.T) {
	t.Parallel()

	t.Run("is not an answer", func(t *testing.T) {
		t.Parallel()

		failing, stalled := newFailingServer(t), newStalledServer(t)

		winner, err := race(t, func() (string, error) {
			return ConfigurableRacer(failing.URL, stalled.URL, 200*time.Millisecond)
		})

		if err == nil {
			t.Errorf("ConfigurableRacer(failing, stalled, 200ms) = %q, nil; want an error. The request to failing "+
				"(%s) returns an error and the one to stalled never ends, so nobody answered. "+
				"Check the error from http.Get before you signal an answer.", winner, failing.URL)
		}
	})

	t.Run("does not end the race", func(t *testing.T) {
		t.Parallel()

		failing, slow := newFailingServer(t), newSlowServer(t)

		winner, err := race(t, func() (string, error) { return Racer(failing.URL, slow.URL) })

		if err != nil {
			t.Fatalf("Racer(failing, slow) returned the error %q; want the slow URL and no error. "+
				"When one request fails, keep waiting for the other.", err)
		}

		if winner != slow.URL {
			t.Errorf("Racer(failing, slow) = %q; want the slow URL %q, the only server that answers", winner, slow.URL)
		}
	})
}

// race runs f and returns its results. It fails the test when f does not
// return within two seconds: in these tests a correct racer returns at once
// or after a 20ms timeout.
func race(t *testing.T, f func() (string, error)) (string, error) {
	t.Helper()

	type result struct {
		winner string
		err    error
	}

	done := make(chan result, 1)

	go func() {
		winner, err := f()
		done <- result{winner, err}
	}()

	select {
	case r := <-done:
		return r.winner, r.err
	case <-time.After(2 * time.Second):
		t.Fatal("the racer did not return within two seconds. It waits for a server that never answers: " +
			"request both URLs at once and use select with a timeout.")

		return "", nil
	}
}

// newFastServer starts a test server that answers every request at once.
func newFastServer(t *testing.T) *httptest.Server {
	t.Helper()

	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(s.Close)

	return s
}

// newSlowServer starts a test server that answers after 50ms, when a request
// to a failing server has normally failed already.
func newSlowServer(t *testing.T) *httptest.Server {
	t.Helper()

	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		time.Sleep(50 * time.Millisecond)
	}))
	t.Cleanup(s.Close)

	return s
}

// newFailingServer starts a test server that closes the connection without an
// answer, so http.Get returns an error.
func newFailingServer(t *testing.T) *httptest.Server {
	t.Helper()

	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler) // net/http closes the connection and logs nothing
	}))
	t.Cleanup(s.Close)

	return s
}

// newStalledServer starts a test server that does not answer until the test
// is over. No timing is involved: a request to it cannot win against a server
// that answers.
func newStalledServer(t *testing.T) *httptest.Server {
	t.Helper()

	release := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))

	// Release the handlers first: Close waits for requests in progress.
	t.Cleanup(func() {
		close(release)
		s.Close()
	})

	return s
}
