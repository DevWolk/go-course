package main

import (
	"context"
	"fmt"
	"sync"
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

		for {
			var v T

			select {
			case x, ok := <-in:
				if !ok {
					return
				}

				v = x
			case <-ctx.Done():
				return
			}

			select {
			case out <- f(v):
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

// Merge sends every value from every input channel on the returned channel,
// in any order. It closes the returned channel once all inputs are closed or
// ctx is done, and all its goroutines exit then.
func Merge[T any](ctx context.Context, ins ...<-chan T) <-chan T {
	out := make(chan T)

	var wg sync.WaitGroup

	for _, in := range ins {
		wg.Go(func() {
			for {
				select {
				case v, ok := <-in:
					if !ok {
						return
					}

					select {
					case out <- v:
					case <-ctx.Done():
						return
					}
				case <-ctx.Done():
					return
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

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
