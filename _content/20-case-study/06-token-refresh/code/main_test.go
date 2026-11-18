package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func clock() time.Time { return now }

// fakeExchange counts exchanges and returns "new-1", "new-2", ... valid for
// an hour. Before it returns, it calls wait, if set.
type fakeExchange struct {
	calls atomic.Int32
	err   error
	wait  func()
}

func (f *fakeExchange) exchange(context.Context) (*Token, error) {
	n := f.calls.Add(1)
	if f.wait != nil {
		f.wait()
	}

	if f.err != nil {
		return nil, f.err
	}

	return &Token{Access: fmt.Sprintf("new-%d", n), ExpiresAt: now.Add(time.Hour)}, nil
}

// within fails the test if fn does not return within a few seconds.
func within(t *testing.T, what string, fn func()) {
	t.Helper()

	done := make(chan struct{})

	go func() {
		defer close(done)
		fn()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s did not return within 5s; is a mutex locked and never unlocked, "+
			"or held while the slow exchange runs?", what)
	}
}

func TestBearer(t *testing.T) {
	tests := []struct {
		name          string
		expiresIn     time.Duration
		want          string
		wantExchanges int32
	}{
		{name: "valid for an hour", expiresIn: time.Hour, want: "old", wantExchanges: 0},
		{name: "valid for 61 seconds", expiresIn: 61 * time.Second, want: "old", wantExchanges: 0},
		{name: "expires within the minute", expiresIn: 30 * time.Second, want: "new-1", wantExchanges: 1},
		{name: "expired an hour ago", expiresIn: -time.Hour, want: "new-1", wantExchanges: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ex := &fakeExchange{}
			c := NewClient(ex.exchange, clock)
			c.SignIn(&Token{Access: "old", ExpiresAt: now.Add(tt.expiresIn)})

			within(t, "Bearer", func() {
				for range 2 {
					got, err := c.Bearer(context.Background())
					if err != nil || got != tt.want {
						t.Errorf("Bearer() = %q, %v; want %q", got, err, tt.want)
					}
				}
			})

			if got := ex.calls.Load(); got != tt.wantExchanges {
				t.Errorf("two Bearer calls made %d exchanges; want %d", got, tt.wantExchanges)
			}
		})
	}
}

func TestBearerNotSignedIn(t *testing.T) {
	ex := &fakeExchange{}
	c := NewClient(ex.exchange, clock)

	within(t, "Bearer", func() {
		if _, err := c.Bearer(context.Background()); !errors.Is(err, ErrNotLoggedIn) {
			t.Errorf("Bearer without a session = %v; want ErrNotLoggedIn", err)
		}
	})

	if ex.calls.Load() != 0 {
		t.Error("Bearer without a session called exchange; there is nothing to refresh")
	}
}

func TestExchangeErrorKeepsSession(t *testing.T) {
	errNetwork := errors.New("network unreachable")
	ex := &fakeExchange{err: errNetwork}
	c := NewClient(ex.exchange, clock)
	c.SignIn(&Token{Access: "old", ExpiresAt: now.Add(-time.Hour)})

	within(t, "Bearer", func() {
		for range 2 {
			if _, err := c.Bearer(context.Background()); !errors.Is(err, errNetwork) {
				t.Errorf("Bearer when the exchange fails = %v; want an error wrapping the exchange's error", err)
			}
		}
	})

	if !c.SignedIn() {
		t.Error("a failed exchange signed the account out; a network error is temporary")
	}

	if got := ex.calls.Load(); got != 2 {
		t.Errorf("two Bearer calls with a failing exchange made %d exchanges; want 2, each call tries again", got)
	}
}

func TestConcurrentCallersShareOneRefresh(t *testing.T) {
	ex := &fakeExchange{wait: func() {
		// Keep the exchange open long enough for every caller to find the
		// token expired.
		time.Sleep(200 * time.Millisecond)
	}}
	c := NewClient(ex.exchange, clock)
	c.SignIn(&Token{Access: "old", ExpiresAt: now.Add(-time.Hour)})

	const callers = 8

	got := make([]string, callers)
	errs := make([]error, callers)

	within(t, "Concurrent Bearer calls", func() {
		var started, done sync.WaitGroup

		started.Add(callers)

		for i := range callers {
			done.Go(func() {
				started.Done()
				started.Wait()

				got[i], errs[i] = c.Bearer(context.Background())
			})
		}

		done.Wait()
	})

	for i := range callers {
		if errs[i] != nil || got[i] != "new-1" {
			t.Errorf("caller %d got %q, %v; want \"new-1\" from the one shared refresh", i, got[i], errs[i])
		}
	}

	if n := ex.calls.Load(); n != 1 {
		t.Errorf("%d callers made %d exchanges; want 1. Hold a refresh mutex around the exchange "+
			"and check the token again after you get it.", callers, n)
	}
}

// blockedRefresh starts Bearer on an expired token with an exchange that
// waits until release is closed. It returns once the exchange has started,
// and a function that waits for Bearer's result.
func blockedRefresh(t *testing.T, c *Client, ex *fakeExchange) (release chan struct{}, result func() (string, error)) {
	t.Helper()

	entered := make(chan struct{})
	release = make(chan struct{})
	ex.wait = func() {
		close(entered)
		<-release
	}

	type answer struct {
		tok string
		err error
	}

	answers := make(chan answer, 1)

	go func() {
		tok, err := c.Bearer(context.Background())
		answers <- answer{tok, err}
	}()

	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("Bearer on an expired token did not call exchange within 5s")
	}

	return release, func() (string, error) {
		select {
		case a := <-answers:
			return a.tok, a.err
		case <-time.After(5 * time.Second):
			t.Fatal("Bearer did not return within 5s after the exchange finished")
			return "", nil
		}
	}
}

func TestStateIsReadableDuringRefresh(t *testing.T) {
	ex := &fakeExchange{}
	c := NewClient(ex.exchange, clock)
	c.SignIn(&Token{Access: "old", ExpiresAt: now.Add(-time.Hour)})

	release, result := blockedRefresh(t, c, ex)
	defer func() {
		close(release)
		_, _ = result()
	}()

	within(t, "SignedIn during a refresh", func() {
		if !c.SignedIn() {
			t.Error("SignedIn() = false during a refresh; want true")
		}
	})
}

func TestSessionChangesDuringRefresh(t *testing.T) {
	tests := []struct {
		name      string
		change    func(c *Client)
		signedIn  bool
		wantToken string
	}{
		{
			name:     "signed out",
			change:   func(c *Client) { c.SignOut() },
			signedIn: false,
		},
		{
			name: "signed out and in again",
			change: func(c *Client) {
				c.SignOut()
				c.SignIn(&Token{Access: "other account", ExpiresAt: now.Add(time.Hour)})
			},
			signedIn:  true,
			wantToken: "other account",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ex := &fakeExchange{}
			c := NewClient(ex.exchange, clock)
			c.SignIn(&Token{Access: "old", ExpiresAt: now.Add(-time.Hour)})

			release, result := blockedRefresh(t, c, ex)
			within(t, "SignOut and SignIn during a refresh", func() { tt.change(c) })
			close(release)

			if tok, err := result(); !errors.Is(err, ErrNotLoggedIn) {
				t.Errorf("Bearer whose session changed during the refresh = %q, %v; "+
					"want an error wrapping ErrNotLoggedIn. Compare gen before and after the exchange.", tok, err)
			}

			if c.SignedIn() != tt.signedIn {
				t.Errorf("SignedIn() = %v after the refresh; want %v", c.SignedIn(), tt.signedIn)
			}

			if !tt.signedIn {
				return
			}

			within(t, "Bearer", func() {
				if tok, err := c.Bearer(context.Background()); tok != tt.wantToken || err != nil {
					t.Errorf("Bearer for the new session = %q, %v; want %q: the old refresh must not "+
						"overwrite the new session's token", tok, err, tt.wantToken)
				}
			})
		})
	}
}
