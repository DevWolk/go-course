package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type result struct {
	value string
	err   error
}

func TestGetCachesValues(t *testing.T) {
	var loads atomic.Int32

	c := NewCache(func(key string) (string, error) {
		loads.Add(1)

		return "value of " + key, nil
	})

	for _, key := range []string{"a", "a", "b", "a", "b"} {
		r := get(t, c, key)
		if r.err != nil || r.value != "value of "+key {
			t.Errorf("Get(%q) = %q, %v; want %q, nil", key, r.value, r.err, "value of "+key)
		}
	}

	if n := loads.Load(); n != 2 {
		t.Errorf("load ran %d times for keys a, a, b, a, b; want 2, once per key", n)
	}
}

func TestGetSharesOneLoad(t *testing.T) {
	ld := newBlockingLoader(nil)
	c := NewCache(ld.load)

	const callers = 10

	results := startGets(c, "a", callers)

	ld.releaseAfterFirstLoad(t)

	for i := range callers {
		r := receive(t, results, `Get("a")`)
		if r.err != nil || r.value != "value of a" {
			t.Errorf("caller %d: Get(%q) = %q, %v; want %q, nil", i, "a", r.value, r.err, "value of a")
		}
	}

	if n := ld.loads.Load(); n != 1 {
		t.Errorf("load ran %d times for %d concurrent Get calls of one key; want 1. "+
			"Record under the mutex that key is being loaded; other callers should wait for that load "+
			"(for example on a channel that the loading caller closes) and use its result.", n, callers)
	}

	before := ld.loads.Load()

	if r := get(t, c, "a"); r.err != nil || r.value != "value of a" {
		t.Errorf("Get(%q) after the load = %q, %v; want the cached %q", "a", r.value, r.err, "value of a")
	}

	if ld.loads.Load() != before {
		t.Errorf("Get(%q) after a successful load called load again; want the cached value", "a")
	}
}

func TestGetDoesNotCacheErrors(t *testing.T) {
	errDown := errors.New("server is down")
	ld := newBlockingLoader(errDown)
	c := NewCache(ld.load)

	const callers = 5

	results := startGets(c, "a", callers)

	ld.releaseAfterFirstLoad(t)

	for i := range callers {
		if r := receive(t, results, `Get("a")`); !errors.Is(r.err, errDown) {
			t.Errorf("caller %d: Get(%q) = %q, %v; want the load's error %q", i, "a", r.value, r.err, errDown)
		}
	}

	if n := ld.loads.Load(); n != 1 {
		t.Errorf("load ran %d times for %d concurrent Get calls of one key; want 1, "+
			"and every caller should get its error", n, callers)
	}

	ld.fail.Store(false)

	if r := get(t, c, "a"); r.err != nil || r.value != "value of a" {
		t.Errorf("Get(%q) after a failed load = %q, %v; want %q, nil. An error must not be cached: call load again.",
			"a", r.value, r.err, "value of a")
	}

	if n := ld.loads.Load(); n != 2 {
		t.Errorf("load ran %d times in total; want 2: one failed load and one more after it", n)
	}
}

func TestGetLoadsKeysInParallel(t *testing.T) {
	ld := newBlockingLoader(nil)
	c := NewCache(func(key string) (string, error) {
		if key == "slow" {
			return ld.load(key)
		}

		return "value of " + key, nil
	})

	slow := startGets(c, "slow", 1)

	select {
	case <-ld.entered:
	case <-time.After(2 * time.Second):
		t.Fatal(`Get("slow") did not call load within 2s`)
	}

	fast := startGets(c, "fast", 1)

	select {
	case r := <-fast:
		if r.err != nil || r.value != "value of fast" {
			t.Errorf("Get(%q) = %q, %v; want %q, nil", "fast", r.value, r.err, "value of fast")
		}
	case <-time.After(time.Second):
		t.Errorf(`Get("fast") did not return within 1s while the load of "slow" was running. ` +
			"Don't hold the mutex while load runs; a slow key must not block the others.")
	}

	close(ld.release)
	receive(t, slow, `Get("slow")`)
}

// blockingLoader is a load function that blocks until release is closed.
type blockingLoader struct {
	loads   atomic.Int32
	fail    atomic.Bool // return err instead of a value
	err     error
	entered chan struct{} // closed when load is first called
	enter   func()
	release chan struct{}
}

func newBlockingLoader(err error) *blockingLoader {
	ld := &blockingLoader{err: err, entered: make(chan struct{}), release: make(chan struct{})}
	ld.enter = sync.OnceFunc(func() { close(ld.entered) })
	ld.fail.Store(err != nil)

	return ld
}

func (ld *blockingLoader) load(key string) (string, error) {
	ld.loads.Add(1)
	ld.enter()
	<-ld.release

	if ld.fail.Load() {
		return "", ld.err
	}

	return "value of " + key, nil
}

// releaseAfterFirstLoad waits until load has been called, gives the other
// callers 300ms to call it too, and then lets every call return.
func (ld *blockingLoader) releaseAfterFirstLoad(t *testing.T) {
	t.Helper()

	select {
	case <-ld.entered:
	case <-time.After(2 * time.Second):
		close(ld.release)
		t.Fatal("no Get call called load within 2s")
	}

	deadline := time.Now().Add(300 * time.Millisecond)
	for ld.loads.Load() == 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	close(ld.release)
}

// startGets calls c.Get(key) from n goroutines and returns their results.
func startGets(c *Cache, key string, n int) <-chan result {
	results := make(chan result, n)

	for range n {
		go func() {
			v, err := c.Get(key)
			results <- result{v, err}
		}()
	}

	return results
}

// get calls c.Get(key) and fails the test if it does not return within 2s.
func get(t *testing.T, c *Cache, key string) result {
	t.Helper()

	return receive(t, startGets(c, key, 1), `Get("`+key+`")`)
}

func receive(t *testing.T, results <-chan result, what string) result {
	t.Helper()

	select {
	case r := <-results:
		return r
	case <-time.After(2 * time.Second):
		t.Fatalf("%s did not return within 2s. Does every waiting caller get woken up when the load finishes?", what)

		return result{}
	}
}
