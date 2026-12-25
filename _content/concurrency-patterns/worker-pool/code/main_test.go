package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestPoolResults(t *testing.T) {
	errSeven := errors.New("job 7 failed")
	work := func(_ context.Context, n int) (int, error) {
		if n == 7 {
			return 0, errSeven
		}

		return n * n, nil
	}

	jobs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for _, limit := range []int{1, 3, len(jobs)} {
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			results := runPool(t, t.Context(), jobs, limit, work)
			if len(results) != len(jobs) {
				t.Fatalf("Pool returned %d results for %d jobs", len(results), len(jobs))
			}

			for i, n := range jobs {
				want := Result{Value: n * n}
				if n == 7 {
					want = Result{Err: errSeven}
				}

				if results[i] != want {
					t.Errorf("results[%d] (job %d) = %+v; want %+v. Store each result at its job's index.", i, n, results[i], want)
				}
			}
		})
	}
}

func TestPoolLimit(t *testing.T) {
	tests := []struct {
		name  string
		jobs  int
		limit int
	}{
		{name: "one at a time", jobs: 20, limit: 1},
		{name: "three at a time", jobs: 20, limit: 3},
		{name: "eight at a time", jobs: 20, limit: 8},
		{name: "fewer jobs than the limit", jobs: 3, limit: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The first calls wait until more than limit calls run at once, or
			// 300ms have passed. With a correct Pool the first limit calls are
			// then all running together; with a Pool that ignores the limit,
			// more calls join them.
			target := int32(min(tt.limit, tt.jobs))
			over := make(chan struct{})
			closeOver := sync.OnceFunc(func() { close(over) })

			var inFlight, peak atomic.Int32

			var gaveUp atomic.Bool

			work := func(_ context.Context, n int) (int, error) {
				now := inFlight.Add(1)
				defer inFlight.Add(-1)

				for {
					p := peak.Load()
					if now <= p || peak.CompareAndSwap(p, now) {
						break
					}
				}

				if now > int32(tt.limit) {
					closeOver()
				}

				if !gaveUp.Load() {
					select {
					case <-over:
					case <-time.After(300 * time.Millisecond):
						gaveUp.Store(true)
					}
				}

				return n, nil
			}

			jobs := make([]int, tt.jobs)
			for i := range jobs {
				jobs[i] = i
			}

			results := runPool(t, t.Context(), jobs, tt.limit, work)

			if got := peak.Load(); got > int32(tt.limit) {
				t.Errorf("%d calls of work ran at once with limit %d. "+
					"Take a slot in a buffered channel of size limit before calling work, and give it back when work returns.",
					got, tt.limit)
			} else if got < target {
				t.Errorf("at most %d calls of work ran at once; with %d jobs and limit %d, Pool should run %d at once",
					got, tt.jobs, tt.limit, target)
			}

			for i, r := range results {
				if r != (Result{Value: i}) {
					t.Errorf("results[%d] = %+v; want {Value:%d Err:<nil>}", i, r, i)
				}
			}
		})
	}
}

func TestPoolCancelled(t *testing.T) {
	jobs := []int{1, 2, 3, 4, 5}

	t.Run("context already cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		var calls atomic.Int32

		results := runPool(t, ctx, jobs, 2, func(_ context.Context, n int) (int, error) {
			calls.Add(1)

			return n, nil
		})

		if n := calls.Load(); n != 0 {
			t.Errorf("work was called %d times with a cancelled context; want 0. "+
				"Check ctx.Err() after taking a slot: when a slot is free and ctx is done, select picks either case.", n)
		}

		checkCancelled(t, results, nil)
	})

	t.Run("first job cancels the rest", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var (
			calls atomic.Int32
			first atomic.Int32
		)

		results := runPool(t, ctx, jobs, 1, func(_ context.Context, n int) (int, error) {
			if calls.Add(1) == 1 {
				first.Store(int32(n))
			}

			cancel()

			return n, nil
		})

		if n := calls.Load(); n != 1 {
			t.Errorf("work was called %d times; want 1. With limit 1 the first call cancels ctx before any other starts, "+
				"so Pool must not call work again. Check ctx.Err() after taking a slot.", n)
		}

		checkCancelled(t, results, map[int]bool{int(first.Load()): true})
	})
}

// TestPoolWaitsForRunningWork cancels ctx while calls of work are running that
// ignore it. It runs in a synctest bubble, where synctest.Wait returns once
// every other goroutine is blocked, so it does not depend on timing.
func TestPoolWaitsForRunningWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var running atomic.Int32

		release := make(chan struct{})
		done := make(chan struct{})

		go func() {
			defer close(done)

			Pool(ctx, []int{1, 2, 3, 4}, 2, func(_ context.Context, n int) (int, error) {
				running.Add(1)
				defer running.Add(-1)

				<-release

				return n, nil
			})
		}()

		synctest.Wait() // work is running and blocked on release
		cancel()
		synctest.Wait() // Pool has done all it can before work returns

		select {
		case <-done:
			t.Errorf("Pool returned after ctx was cancelled, while %d calls of work were still running. "+
				"Wait for every goroutine you started, also when ctx is done.", running.Load())
		default:
		}

		close(release)
		<-done
	})
}

// checkCancelled checks that every job not in ran has Err context.Canceled
// and every job in ran succeeded.
func checkCancelled(t *testing.T, results []Result, ran map[int]bool) {
	t.Helper()

	for i, r := range results {
		job := i + 1

		switch {
		case ran[job] && r.Err != nil:
			t.Errorf("results[%d] (job %d) has Err %v; work ran for this job and returned no error", i, job, r.Err)
		case !ran[job] && !errors.Is(r.Err, context.Canceled):
			t.Errorf("results[%d] (job %d) = %+v; want Err context.Canceled for a job that did not run", i, job, r)
		}
	}
}

// runPool calls Pool and fails the test if it does not return within five
// seconds.
func runPool(t *testing.T, ctx context.Context, jobs []int, limit int, work func(context.Context, int) (int, error)) []Result {
	t.Helper()

	done := make(chan []Result, 1)

	go func() { done <- Pool(ctx, slices.Clone(jobs), limit, work) }()

	select {
	case r := <-done:
		return r
	case <-time.After(5 * time.Second):
		t.Fatalf("Pool(ctx, %v, %d, work) did not return within 5s", jobs, limit)

		return nil
	}
}
