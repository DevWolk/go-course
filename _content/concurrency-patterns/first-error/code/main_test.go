package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestGroupWithoutErrors(t *testing.T) {
	g, ctx := WithContext(t.Context())
	release := make(chan struct{})

	for range 5 {
		g.Go(func() error {
			<-release

			return nil
		})
	}

	if err := ctx.Err(); err != nil {
		t.Fatalf("the context was cancelled (%v) while the functions were still running and none had failed", err)
	}

	close(release)

	if err := wait(t, g, ""); err != nil {
		t.Errorf("Wait() = %v; want nil when every function returned nil", err)
	}

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("after Wait, ctx.Err() = %v; want context.Canceled. Wait must cancel the context, "+
			"so that nothing started with it keeps running.", ctx.Err())
	}

	if cause := context.Cause(ctx); !errors.Is(cause, context.Canceled) {
		t.Errorf("after Wait, context.Cause(ctx) = %v; want context.Canceled when no function failed. "+
			"Call cancel(nil) in that case.", cause)
	}
}

func TestGroupFirstError(t *testing.T) {
	errFirst := errors.New("first error")
	g, ctx := WithContext(t.Context())

	// Only the first function can fail first: the others return only after
	// the context is cancelled.
	g.Go(func() error { return errFirst })
	g.Go(func() error {
		<-ctx.Done()

		return ctx.Err()
	})
	g.Go(func() error {
		<-ctx.Done()

		return errors.New("an error after cancellation")
	})

	err := wait(t, g, "Two functions wait for ctx.Done(); cancel the context when the first error arrives.")

	if !errors.Is(err, errFirst) {
		t.Errorf("Wait() = %v; want the first error %q", err, errFirst)
	}

	if cause := context.Cause(ctx); !errors.Is(cause, errFirst) {
		t.Errorf("context.Cause(ctx) = %v; want the first error %q. Pass it to the CancelCauseFunc.", cause, errFirst)
	}
}

// TestGroupManyErrors repeats the same round, because a Group that stores the
// error and cancels in two separate steps gets only a few rounds wrong.
func TestGroupManyErrors(t *testing.T) {
	const (
		rounds = 2000
		n      = 50
	)

	for range rounds {
		g, ctx := WithContext(t.Context())
		start := make(chan struct{})

		for i := range n {
			g.Go(func() error {
				<-start

				return fmt.Errorf("error %d", i)
			})
		}

		close(start) // all functions fail at about the same time

		err := wait(t, g, "")
		if err == nil {
			t.Fatalf("Wait() = nil; want one of the %d errors", n)
		}

		if cause := context.Cause(ctx); cause != err {
			t.Fatalf("Wait() = %q but context.Cause(ctx) = %v; both should be the same first error. "+
				"Store the error and cancel with it in one step that only the first failing function performs, "+
				"for example inside a sync.Once.", err, cause)
		}
	}
}

func TestGroupParentCancelled(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())
	g, ctx := WithContext(parent)

	var started sync.WaitGroup

	started.Add(1)
	g.Go(func() error {
		started.Done()
		<-ctx.Done()

		return ctx.Err()
	})

	started.Wait()
	cancel() // cancelling the parent also cancels ctx

	if err := wait(t, g, ""); !errors.Is(err, context.Canceled) {
		t.Errorf("Wait() = %v; want context.Canceled, the error the only function returned", err)
	}
}

// wait calls g.Wait and fails the test with hint if it does not return within
// two seconds.
func wait(t *testing.T, g *Group, hint string) error {
	t.Helper()

	done := make(chan error, 1)

	go func() { done <- g.Wait() }()

	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		t.Fatalf("Wait did not return within 2s. %s", hint)

		return nil
	}
}
