package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// A Source looks up a value, for example from one of several mirrors. When
// ctx is done, it returns soon with an error that wraps ctx.Err().
type Source func(ctx context.Context) (string, error)

// First asks every source at once, each in its own goroutine, and returns the
// first successful answer.
//
// The sources get at most timeout, and less if ctx ends sooner. When First
// returns, it cancels the sources that are still working, and none of the
// goroutines it started is left blocked. If every source fails, including
// when the time runs out, the error wraps all of their errors. With no
// sources, First returns an error.
func First(ctx context.Context, timeout time.Duration, sources ...Source) (string, error) {
	if len(sources) == 0 {
		return "", errors.New("first: no sources")
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel() // stops the sources that are still working

	type result struct {
		value string
		err   error
	}

	// Room for every result: a goroutine that finishes after First has
	// returned can still send, and then it ends.
	results := make(chan result, len(sources))

	for _, src := range sources {
		go func() {
			value, err := src(ctx)
			results <- result{value, err}
		}()
	}

	var errs []error

	for range sources {
		r := <-results
		if r.err == nil {
			return r.value, nil
		}

		errs = append(errs, r.err)
	}

	return "", fmt.Errorf("first: every source failed: %w", errors.Join(errs...))
}

// mirror returns a Source that answers after delay.
func mirror(name string, delay time.Duration) Source {
	return func(ctx context.Context) (string, error) {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-timer.C:
			return "answer from " + name, nil
		case <-ctx.Done():
			return "", fmt.Errorf("%s: %w", name, ctx.Err())
		}
	}
}

func broken(ctx context.Context) (string, error) {
	return "", errors.New("broken: connection refused")
}

func main() {
	answer, err := First(context.Background(), 100*time.Millisecond,
		mirror("slow", 50*time.Millisecond), broken, mirror("fast", 5*time.Millisecond))
	fmt.Printf("answer %q, error %v\n", answer, err)

	answer, err = First(context.Background(), 10*time.Millisecond, mirror("slow", time.Second), broken)
	fmt.Printf("answer %q, error %v\n", answer, err)
}
