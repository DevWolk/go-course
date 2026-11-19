package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const rawLimits = "daily=500 burst=20"

// parses counts calls of the function below. Only that function changes it,
// and OnceValues runs it once, so no lock is needed.
var parses int

// limits parses rawLimits on its first call and returns the same map and
// error on every later call. Callers must not modify the map.
var limits = sync.OnceValues(func() (map[string]int, error) {
	parses++

	m := map[string]int{}

	for field := range strings.FieldsSeq(rawLimits) {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return nil, fmt.Errorf("limit %q has no '='", field)
		}

		n, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("limit %s: %w", key, err)
		}

		m[key] = n
	}

	return m, nil
})

// Conn can be closed more than once: Close closes the channel only the first
// time, because closing a closed channel panics.
type Conn struct {
	closeOnce sync.Once
	done      chan struct{}
}

func (c *Conn) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		fmt.Println("conn closed")
	})
}

// acquire takes a named resource and returns the function that releases it.
// The release function does its work only on the first call.
func acquire(name string) (release func()) {
	fmt.Println("acquire", name)

	return sync.OnceFunc(func() { fmt.Println("release", name) })
}

func main() {
	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			if _, err := limits(); err != nil {
				fmt.Println(err)
			}
		})
	}

	wg.Wait()

	m, err := limits()
	fmt.Println("limits:", m, "error:", err, "parses:", parses)

	c := &Conn{done: make(chan struct{})}
	c.Close()
	c.Close() // does nothing

	release := acquire("watch")
	defer release() // a second call: does nothing

	release() // release early, before the slow part below
	fmt.Println("doing something slow without the watch")
}
