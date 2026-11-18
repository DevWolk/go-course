package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// wait bounds every wait in these tests.
const wait = 2 * time.Second

var (
	errA = errors.New("mirror a: connection refused")
	errB = errors.New("mirror b: not found")
)

// now is a closed channel: a fake source that waits on it answers at once.
var now = func() chan struct{} {
	ch := make(chan struct{})
	close(ch)

	return ch
}()

// never is a nil channel: a fake source that waits on it answers only when
// its context is done.
var never chan struct{}

// fakes counts the fake sources that started and those still running.
type fakes struct {
	started atomic.Int32
	running atomic.Int32
}

// source returns a Source that answers value, or fails with err, once
// release is closed. If its context ends first, it fails with ctx.Err().
func (f *fakes) source(name, value string, err error, release <-chan struct{}) Source {
	return func(ctx context.Context) (string, error) {
		f.started.Add(1)
		f.running.Add(1)
		defer f.running.Add(-1)

		select {
		case <-release:
			return value, err
		case <-ctx.Done():
			return "", fmt.Errorf("%s: %w", name, ctx.Err())
		}
	}
}

func TestFirst(t *testing.T) {
	tests := []struct {
		name      string
		cancelled bool          // the caller's context is cancelled before the call
		timeout   time.Duration // passed to First
		sources   func(f *fakes) []Source
		want      string
		wantErrs  []error // errors.Is must match each; empty means no error
	}{
		{
			name:    "the first source answers at once",
			timeout: time.Minute,
			sources: func(f *fakes) []Source {
				return []Source{
					f.source("a", "answer a", nil, now),
					f.source("b", "answer b", nil, never),
					f.source("c", "answer c", nil, never),
				}
			},
			want: "answer a",
		},
		{
			name:    "the last source answers at once",
			timeout: time.Minute,
			sources: func(f *fakes) []Source {
				return []Source{
					f.source("a", "answer a", nil, never),
					f.source("b", "answer b", nil, never),
					f.source("c", "answer c", nil, now),
				}
			},
			want: "answer c",
		},
		{
			name:    "one source fails, another answers",
			timeout: time.Minute,
			sources: func(f *fakes) []Source {
				return []Source{
					f.source("a", "", errA, now),
					f.source("b", "answer b", nil, now),
					f.source("c", "answer c", nil, never),
				}
			},
			want: "answer b",
		},
		{
			name:    "every source fails",
			timeout: time.Minute,
			sources: func(f *fakes) []Source {
				return []Source{
					f.source("a", "", errA, now),
					f.source("b", "", errB, now),
				}
			},
			wantErrs: []error{errA, errB},
		},
		{
			name:    "the time runs out",
			timeout: 20 * time.Millisecond,
			sources: func(f *fakes) []Source {
				return []Source{
					f.source("a", "answer a", nil, never),
					f.source("b", "answer b", nil, never),
				}
			},
			wantErrs: []error{context.DeadlineExceeded},
		},
		{
			name:      "the caller has cancelled",
			cancelled: true,
			timeout:   time.Minute,
			sources: func(f *fakes) []Source {
				return []Source{
					f.source("a", "answer a", nil, never),
					f.source("b", "answer b", nil, never),
				}
			},
			wantErrs: []error{context.Canceled},
		},
		{
			name:     "no sources",
			timeout:  time.Minute,
			sources:  func(*fakes) []Source { return nil },
			wantErrs: []error{nil}, // any error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			if tt.cancelled {
				cancel()
			}

			f := new(fakes)
			sources := tt.sources(f)
			before := runtime.NumGoroutine()

			type result struct {
				value string
				err   error
			}

			done := make(chan result, 1)
			go func() {
				v, err := First(ctx, tt.timeout, sources...)
				done <- result{v, err}
			}()

			var got result
			select {
			case got = <-done:
			case <-time.After(wait):
				t.Fatalf("First did not return within %v. Return as soon as one source answers or all have failed; "+
					"the sources stop when the context you give them is done", wait)
			}

			checkResult(t, got.value, got.err, tt.want, tt.wantErrs)

			if !t.Failed() {
				checkCleanUp(t, f, len(sources), before)
			}
		})
	}
}

func checkResult(t *testing.T, value string, err error, want string, wantErrs []error) {
	t.Helper()

	if len(wantErrs) == 0 {
		if err != nil || value != want {
			t.Errorf("First returned (%q, %v); want (%q, nil)", value, err, want)
		}

		return
	}

	if err == nil {
		t.Errorf("First returned (%q, nil); want an error", value)
		return
	}

	for _, w := range wantErrs {
		if w != nil && !errors.Is(err, w) {
			t.Errorf("First returned error %q; errors.Is(err, %q) is false. "+
				"Collect the sources' errors and return errors.Join of them", err, w)
		}
	}
}

// checkCleanUp waits for every source to start and stop, and for the
// goroutines First started to end.
func checkCleanUp(t *testing.T, f *fakes, sources, before int) {
	t.Helper()

	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if int(f.started.Load()) == sources && f.running.Load() == 0 && runtime.NumGoroutine() <= before {
			return
		}

		time.Sleep(time.Millisecond)
	}

	switch started, running := f.started.Load(), f.running.Load(); {
	case int(started) < sources:
		t.Errorf("only %d of %d sources were called. Call every source, each in its own goroutine", started, sources)
	case running > 0:
		t.Errorf("sources still running %v after First returned: %d. "+
			"Derive a context with context.WithTimeout and defer its cancel, so returning cancels them", wait, running)
	default:
		t.Errorf("goroutines still alive %v after First returned, although the sources had stopped: %d. "+
			"Probably a goroutine is blocked sending its result that nobody reads: "+
			"make the results channel buffered, with room for every source",
			wait, runtime.NumGoroutine()-before)
	}
}
