package main

import (
	"context"
	"fmt"
)

// Generate sends 1, 2, ..., n on the returned channel and closes it. It stops
// early when ctx is done.
func Generate(ctx context.Context, n int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for i := 1; i <= n; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

// Map starts a goroutine that sends f(v) for every v received from in. It
// closes the returned channel when in is closed or ctx is done, and its
// goroutine exits then, even if nobody reads the returned channel any more.
func Map[T, U any](ctx context.Context, in <-chan T, f func(T) U) <-chan U {
	out := make(chan U)

	go func() {
		defer close(out)

		// TODO: stop when ctx is done, both while waiting for a value from in
		// and while waiting to send on out.
		for v := range in {
			out <- f(v)
		}
	}()

	return out
}

// Merge sends every value from every input channel on the returned channel,
// in any order. It closes the returned channel once all inputs are closed or
// ctx is done, and all its goroutines exit then.
func Merge[T any](ctx context.Context, ins ...<-chan T) <-chan T {
	out := make(chan T)

	// TODO: start one goroutine per input that forwards its values to out,
	// and close out after all of them have finished.
	close(out)

	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	square := func(n int) int { return n * n }

	// Fan out: three Map stages read from the same channel.
	numbers := Generate(ctx, 100)
	a := Map(ctx, numbers, square)
	b := Map(ctx, numbers, square)
	c := Map(ctx, numbers, square)

	// Fan in: Merge combines their results.
	sum := 0
	for v := range Merge(ctx, a, b, c) {
		sum += v
	}

	fmt.Println("sum of squares 1..100:", sum) // 338350
}
