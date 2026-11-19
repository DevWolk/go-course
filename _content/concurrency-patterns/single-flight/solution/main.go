package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// call is one load in progress. Its fields are set before done is closed.
type call struct {
	done  chan struct{}
	value string
	err   error
}

// Cache keeps the values that load returns, so each key is loaded once.
type Cache struct {
	load func(key string) (string, error)

	mu      sync.Mutex
	values  map[string]string // keys that loaded successfully
	loading map[string]*call  // keys being loaded now
}

// NewCache returns an empty cache that calls load on a miss.
func NewCache(load func(key string) (string, error)) *Cache {
	return &Cache{load: load, values: map[string]string{}, loading: map[string]*call{}}
}

// Get returns the value for key, calling load if it is not cached.
//
// While a load for key is running, other Get calls for key wait for it and
// return its result instead of calling load again. A value is cached; an
// error is returned to every caller that waited for that load but not
// cached, so the next Get calls load again. Loads of different keys run at
// the same time.
func (c *Cache) Get(key string) (string, error) {
	c.mu.Lock()
	if v, ok := c.values[key]; ok {
		c.mu.Unlock()
		return v, nil
	}

	if cl, ok := c.loading[key]; ok {
		c.mu.Unlock()
		<-cl.done // wait for the caller that is loading key

		return cl.value, cl.err
	}

	cl := &call{done: make(chan struct{})}
	c.loading[key] = cl
	c.mu.Unlock()

	// Load without holding the lock, so other keys are not blocked.
	cl.value, cl.err = c.load(key)

	c.mu.Lock()
	delete(c.loading, key)

	if cl.err == nil {
		c.values[key] = cl.value
	}
	c.mu.Unlock()

	close(cl.done) // wake the waiters; they read cl.value and cl.err

	return cl.value, cl.err
}

func main() {
	var loads atomic.Int32

	// fetchToken stands in for a slow request to a sign-in server.
	fetchToken := func(account string) (string, error) {
		loads.Add(1)
		time.Sleep(100 * time.Millisecond)

		return "token for " + account, nil
	}

	cache := NewCache(fetchToken)

	var wg sync.WaitGroup

	for range 5 {
		wg.Go(func() {
			token, err := cache.Get("alice")
			fmt.Println(token, err)
		})
	}

	wg.Wait()

	fmt.Println("tokens fetched:", loads.Load())
}
