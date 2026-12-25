package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// wait is how long a test waits for Drain to return before it fails.
const wait = time.Second

type drainResult struct {
	n   int
	err error
}

func TestDrain(t *testing.T) {
	tests := []struct {
		name string
		// setup returns the arguments for Drain.
		setup   func(t *testing.T) (ctx context.Context, jobs <-chan string, handle func(string))
		wantN   int
		wantErr error // nil, context.Canceled or context.DeadlineExceeded
		hint    string
	}{
		{
			name: "all jobs, then the channel is closed",
			setup: func(t *testing.T) (context.Context, <-chan string, func(string)) {
				return t.Context(), closedJobs("a", "b", "c"), func(string) {}
			},
			wantN: 3,
		},
		{
			name: "context cancelled before the first job",
			setup: func(t *testing.T) (context.Context, <-chan string, func(string)) {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()

				return ctx, closedJobs("a", "b", "c"), func(string) {}
			},
			wantN:   0,
			wantErr: context.Canceled,
			hint:    "check ctx.Err() at the top of each turn of the loop, before you take a job",
		},
		{
			name: "handler cancels during the second job",
			setup: func(t *testing.T) (context.Context, <-chan string, func(string)) {
				ctx, cancel := context.WithCancel(t.Context())
				t.Cleanup(cancel)

				handled := 0
				handle := func(string) {
					handled++
					if handled == 2 {
						cancel()
					}
				}

				return ctx, closedJobs("a", "b", "c", "d", "e"), handle
			},
			wantN:   2,
			wantErr: context.Canceled,
			hint: "jobs c, d and e are already waiting in the channel, so a select between the channel and ctx.Done() " +
				"may pick a job; check ctx.Err() before each job",
		},
		{
			name: "cancelled while waiting for a job",
			setup: func(t *testing.T) (context.Context, <-chan string, func(string)) {
				ctx, cancel := context.WithCancel(t.Context())
				t.Cleanup(cancel)

				jobs := make(chan string) // never closed
				go func() {
					select {
					case jobs <- "a": // Drain has received the job
					case <-ctx.Done():
					}

					cancel()
				}()

				return ctx, jobs, func(string) {}
			},
			wantN:   1,
			wantErr: context.Canceled,
			hint: "wait for the next job in a select that also has a case <-ctx.Done(), and handle a job once you have " +
				"received it: check ctx.Err() before the select, not between the receive and handle",
		},
		{
			name: "deadline passes while waiting for a job",
			setup: func(t *testing.T) (context.Context, <-chan string, func(string)) {
				ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
				t.Cleanup(cancel)

				return ctx, make(chan string), func(string) {}
			},
			wantN:   0,
			wantErr: context.DeadlineExceeded,
			hint:    "wait in a select with a case <-ctx.Done() and return ctx.Err(); after a deadline it is context.DeadlineExceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// select picks at random among ready cases, so a wrong Drain can
			// pass once by luck. Each case runs several times.
			for range runs {
				if !checkDrain(t, tt.setup, tt.wantN, tt.wantErr, tt.hint) {
					return
				}
			}
		})
	}
}

// runs is how many times each case runs.
const runs = 20

// checkDrain runs Drain once and reports whether it behaved.
func checkDrain(t *testing.T, setup func(*testing.T) (context.Context, <-chan string, func(string)),
	wantN int, wantErr error, hint string,
) bool {
	t.Helper()

	ctx, jobs, handle := setup(t)

	done := make(chan drainResult, 1)
	go func() {
		n, err := Drain(ctx, jobs, handle)
		done <- drainResult{n, err}
	}()

	var got drainResult
	select {
	case got = <-done:
	case <-time.After(wait):
		t.Errorf("Drain did not return within %v. Hint: %s", wait, hint)
		return false
	}

	ok := true

	if got.n != wantN {
		msg := fmt.Sprintf("Drain handled %d jobs; want %d", got.n, wantN)
		if hint != "" {
			msg += ". Hint: " + hint
		}

		t.Error(msg)

		ok = false
	}

	switch {
	case wantErr == nil && got.err != nil:
		t.Errorf("Drain returned error %q; want nil", got.err)
		ok = false
	case wantErr != nil && !errors.Is(got.err, wantErr):
		t.Errorf("Drain returned error %v; want %v. Hint: %s", got.err, wantErr, hint)
		ok = false
	}

	return ok
}

// closedJobs returns a closed channel that holds jobs.
func closedJobs(jobs ...string) <-chan string {
	ch := make(chan string, len(jobs))
	for _, j := range jobs {
		ch <- j
	}

	close(ch)

	return ch
}
