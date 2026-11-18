package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var errDisconnected = errors.New("watch disconnected")

// work pretends to take d. It stops early when ctx is done.
func work(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("work: %w", ctx.Err())
	}
}

// describe says why a call to work ended.
func describe(err error) string {
	switch {
	case err == nil:
		return "finished"
	case errors.Is(err, context.DeadlineExceeded):
		return "ran out of time: " + err.Error()
	case errors.Is(err, context.Canceled):
		return "cancelled: " + err.Error()
	default:
		return "failed: " + err.Error()
	}
}

func main() {
	// 1. A timeout: the work needs 200 ms, the context allows 20 ms.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	fmt.Println("slow work:", describe(work(ctx, 200*time.Millisecond)))

	// 2. The same timeout, but the work is fast enough.
	ctx, cancel = context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	fmt.Println("fast work:", describe(work(ctx, time.Millisecond)))

	// 3. Cancelled by hand before the deadline.
	ctx, cancel = context.WithTimeout(context.Background(), time.Hour)
	cancel()
	fmt.Println("cancelled early:", describe(work(ctx, 200*time.Millisecond)))

	// 4. A child cannot outlive its parent: asking for an hour inside a
	//    parent with 50 ms left still gives the parent's deadline.
	parent, cancelParent := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelParent()

	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()

	parentDeadline, _ := parent.Deadline()
	childDeadline, _ := child.Deadline()
	fmt.Println("child deadline == parent deadline:", childDeadline.Equal(parentDeadline))

	_, hasDeadline := context.Background().Deadline()
	fmt.Println("Background has a deadline:", hasDeadline)

	// 5. A cause says why a context was cancelled.
	ctx, cancelCause := context.WithCancelCause(context.Background())
	cancelCause(errDisconnected)
	fmt.Println("ctx.Err():", ctx.Err())
	fmt.Println("context.Cause(ctx):", context.Cause(ctx))

	ctx, cancel = context.WithTimeoutCause(context.Background(), time.Millisecond, errors.New("upload took too long"))
	defer cancel()

	<-ctx.Done()
	fmt.Println("ctx.Err():", ctx.Err())
	fmt.Println("context.Cause(ctx):", context.Cause(ctx))

	// Without a cause, Cause returns the same as Err.
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	fmt.Println("no cause given:", context.Cause(ctx))
}
