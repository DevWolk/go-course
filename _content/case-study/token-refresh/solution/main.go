package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ErrNotLoggedIn means there is no signed-in account.
var ErrNotLoggedIn = errors.New("not signed in")

// Token is a short-lived access token.
type Token struct {
	Access    string
	ExpiresAt time.Time
}

// expired reports whether t is missing or expires within a minute of now.
func (t *Token) expired(now time.Time) bool {
	return t == nil || t.ExpiresAt.Add(-time.Minute).Before(now)
}

// Client holds a signed-in session. It is safe for concurrent use.
type Client struct {
	exchange func(context.Context) (*Token, error) // gets a new token; slow
	now      func() time.Time

	mu       sync.Mutex // guards gen, signedIn and token
	gen      uint64     // changes on every SignIn and SignOut
	signedIn bool
	token    *Token

	// refreshMu lets one caller exchange an expired token while the others
	// wait and use its result.
	refreshMu sync.Mutex
}

// NewClient returns a client that is not signed in. exchange trades the
// sign-in for a new access token; now tells the time.
func NewClient(exchange func(context.Context) (*Token, error), now func() time.Time) *Client {
	return &Client{exchange: exchange, now: now}
}

// SignIn starts a new session with tok.
func (c *Client) SignIn(tok *Token) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.gen++
	c.signedIn = true
	c.token = tok
}

// SignOut ends the session.
func (c *Client) SignOut() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.gen++
	c.signedIn = false
	c.token = nil
}

// SignedIn reports whether there is a session.
func (c *Client) SignedIn() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.signedIn
}

// state returns a consistent snapshot of the session.
func (c *Client) state() (gen uint64, signedIn bool, tok *Token) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.gen, c.signedIn, c.token
}

// Bearer returns a valid access token, refreshing it when it has expired.
func (c *Client) Bearer(ctx context.Context) (string, error) {
	_, signedIn, tok := c.state()
	if !signedIn {
		return "", ErrNotLoggedIn
	}

	if !tok.expired(c.now()) {
		return tok.Access, nil
	}

	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	// Another caller may have refreshed, or the account may have signed out,
	// while this one waited.
	gen, signedIn, tok := c.state()
	if !signedIn {
		return "", ErrNotLoggedIn
	}

	if !tok.expired(c.now()) {
		return tok.Access, nil
	}

	n, err := c.exchange(ctx)
	if err != nil {
		return "", fmt.Errorf("refresh token: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.gen != gen {
		return "", fmt.Errorf("%w: the account changed during the refresh; retry", ErrNotLoggedIn)
	}

	c.token = n

	return n.Access, nil
}

func main() {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	var exchanges atomic.Int32

	c := NewClient(func(ctx context.Context) (*Token, error) {
		n := exchanges.Add(1)
		time.Sleep(100 * time.Millisecond) // a slow network call

		return &Token{Access: fmt.Sprintf("token-%d", n), ExpiresAt: start.Add(time.Hour)}, nil
	}, func() time.Time { return start })

	c.SignIn(&Token{Access: "token-0", ExpiresAt: start.Add(-time.Minute)})

	var wg sync.WaitGroup

	for i := range 5 {
		wg.Go(func() {
			tok, err := c.Bearer(context.Background())
			fmt.Printf("caller %d: %s %v\n", i, tok, err)
		})
	}

	wg.Wait()
	fmt.Println("exchanges:", exchanges.Load())
}
