package main

import (
	"errors"
	"fmt"
)

// main calls Use with openers like the ones in its tests.
func main() {
	res := &demoResource{}
	err := Use(func() (Resource, error) { return res, nil }, "hello")
	fmt.Printf("Use(opener that works, %q) = %v\n", "hello", err)
	fmt.Printf("  Frob got %q, Close was called %d time(s)\n", res.frobbed, res.closed)

	failures := 0
	res = &demoResource{}
	flaky := func() (Resource, error) {
		if failures < 3 {
			failures++
			return nil, TransientError{err: errors.New("some error")}
		}

		return res, nil
	}
	err = Use(flaky, "hello")
	fmt.Printf("Use(opener that fails 3 times with a TransientError, %q) = %v\n", "hello", err)
	fmt.Printf("  Frob got %q, Close was called %d time(s)\n", res.frobbed, res.closed)

	broken := func() (Resource, error) { return nil, errors.New("too awesome") }
	fmt.Printf("Use(opener that fails with %q, %q) = %v\n", "too awesome", "hello", Use(broken, "hello"))
}

// demoResource is a Resource that records what Use does with it.
type demoResource struct {
	frobbed string
	closed  int
}

func (r *demoResource) Close() error {
	r.closed++

	return nil
}

func (r *demoResource) Frob(input string) { r.frobbed = input }

func (r *demoResource) Defrob(string) {}
