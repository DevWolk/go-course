package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Result is the outcome of one job.
type Result struct {
	Value int
	Err   error
}

// Pool calls work for every job and returns the results in job order.
//
// At most limit calls of work run at the same time; limit must be at least 1.
// Once ctx is done, Pool does not call work for any more jobs; such a job's
// Err is ctx.Err(). Pool returns after every call of work it started has
// returned.
func Pool(ctx context.Context, jobs []int, limit int, work func(context.Context, int) (int, error)) []Result {
	results := make([]Result, len(jobs))
	sem := make(chan struct{}, limit) // one element per call in flight

	var wg sync.WaitGroup

	for i, job := range jobs {
		wg.Go(func() {
			select {
			case sem <- struct{}{}: // take a slot
			case <-ctx.Done():
				results[i].Err = ctx.Err()
				return
			}

			defer func() { <-sem }() // give the slot back

			// When a slot is free and ctx is done at the same time, select
			// picks either case, so check ctx again.
			if err := ctx.Err(); err != nil {
				results[i].Err = err
				return
			}

			v, err := work(ctx, job)
			results[i] = Result{Value: v, Err: err}
		})
	}

	wg.Wait()

	return results
}

func main() {
	slowSquare := func(_ context.Context, n int) (int, error) {
		time.Sleep(100 * time.Millisecond)

		return n * n, nil
	}

	start := time.Now()
	results := Pool(context.Background(), []int{1, 2, 3, 4, 5, 6}, 2, slowSquare)

	// With limit 2, six jobs of 100ms take about 300ms.
	fmt.Println(results, "in", time.Since(start).Round(100*time.Millisecond))
}
