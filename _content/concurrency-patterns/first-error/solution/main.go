package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// A Group runs functions in goroutines, waits for them and reports the first
// error any of them returned.
type Group struct {
	wg     sync.WaitGroup
	cancel context.CancelCauseFunc

	errOnce sync.Once // makes sure only the first error is stored
	err     error
}

// WithContext returns a new Group and a context derived from ctx. The context
// is cancelled with the first error as its cause when a function started by
// Go returns an error, or when Wait returns, whichever happens first.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)

	return &Group{cancel: cancel}, ctx
}

// Go calls f in a new goroutine.
func (g *Group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				g.cancel(err)
			})
		}
	})
}

// Wait waits until every function started by Go has returned, cancels the
// context, and returns the first error, or nil if there was none.
func (g *Group) Wait() error {
	g.wg.Wait()

	// Every function has returned, so g.err no longer changes. If an error
	// already cancelled the context, this call does nothing; otherwise the
	// cause is context.Canceled.
	g.cancel(g.err)

	return g.err
}

// download pretends to download name, which takes d. It returns an error
// after d if fail is set, and stops early when ctx is done.
func download(ctx context.Context, name string, d time.Duration, fail bool) error {
	select {
	case <-time.After(d):
		if fail {
			return fmt.Errorf("download %s: connection reset", name)
		}

		fmt.Println(name, "done")

		return nil
	case <-ctx.Done():
		fmt.Println(name, "stopped:", context.Cause(ctx))

		return ctx.Err()
	}
}

func main() {
	start := time.Now()
	g, ctx := WithContext(context.Background())

	g.Go(func() error { return download(ctx, "small.fit", 50*time.Millisecond, false) })
	g.Go(func() error { return download(ctx, "map.img", 100*time.Millisecond, true) })
	g.Go(func() error { return download(ctx, "firmware.gcd", 2*time.Second, false) })

	err := g.Wait()
	fmt.Println("Wait returned", err, "after", time.Since(start).Round(50*time.Millisecond))
}
