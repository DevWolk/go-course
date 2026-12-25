package main

import (
	"context"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

// These tests count goroutines, so none of them calls t.Parallel.

func TestMap(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	got := collect(t, startMap(t, ctx, Generate(ctx, 5), func(n int) int { return n * 10 }),
		"Map(ctx, Generate(ctx, 5), times10)", "Close out when in is closed.")

	if want := []int{10, 20, 30, 40, 50}; !slices.Equal(got, want) {
		t.Errorf("Map(ctx, Generate(ctx, 5), times10) sent %v; want %v", got, want)
	}
}

func TestMapStopsWhenNobodyReads(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	before := settledGoroutines()
	in, stop := endless()
	out := startMap(t, ctx, in, func(n int) int { return n * 10 })

	for range 3 {
		receive(t, out, "Map(ctx, in, times10)")
	}

	cancel() // and read nothing more from out
	stop()   // in stays open, but its sender exits

	if n := goroutinesAfter(before); n > before {
		t.Errorf("%d goroutine(s) still running 1s after ctx was cancelled. "+
			"Map's goroutine is probably blocked sending on out, which nobody reads any more, "+
			"or receiving from in, which nobody sends on any more. "+
			"Do both in a select that also waits on ctx.Done().", n-before)
	}
}

func TestMapStopsWhenInputNeverCloses(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	before := settledGoroutines()
	in := make(chan int) // nobody sends on it or closes it
	out := startMap(t, ctx, in, func(n int) int { return n * 10 })

	cancel()

	collect(t, out, "Map with an input that is never closed, after ctx was cancelled",
		"Map is probably blocked receiving from in: receive in a select that also waits on ctx.Done().")

	if n := goroutinesAfter(before); n > before {
		t.Errorf("%d goroutine(s) still running 1s after ctx was cancelled", n-before)
	}
}

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		ins  [][]int
		want []int
	}{
		{name: "no inputs", ins: nil, want: nil},
		{name: "one input", ins: [][]int{{1, 2, 3}}, want: []int{1, 2, 3}},
		{name: "three inputs", ins: [][]int{{1, 4}, {2, 5, 7}, {3, 6}}, want: []int{1, 2, 3, 4, 5, 6, 7}},
		{name: "an empty input", ins: [][]int{{1}, {}, {2}}, want: []int{1, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			chans := make([]<-chan int, len(tt.ins))
			for i, values := range tt.ins {
				chans[i] = from(values...)
			}

			got := collect(t, startMerge(t, ctx, chans...), "Merge", "Close out after every input is closed and all values are sent.")
			slices.Sort(got)

			if !slices.Equal(got, tt.want) {
				t.Errorf("Merge of %v sent %v; want %v in any order. "+
					"Start one goroutine per input that forwards its values, and close out after all of them finish.",
					tt.ins, got, tt.want)
			}
		})
	}
}

func TestMergeStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	before := settledGoroutines()
	out := startMerge(t, ctx, make(chan int), make(chan int)) // inputs that never close

	cancel()

	collect(t, out, "Merge with inputs that are never closed, after ctx was cancelled",
		"Receive from each input in a select that also waits on ctx.Done().")

	if n := goroutinesAfter(before); n > before {
		t.Errorf("%d goroutine(s) still running 1s after ctx was cancelled", n-before)
	}
}

func TestMergeStopsWhenNobodyReads(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	before := settledGoroutines()
	a, stopA := endless()
	b, stopB := endless()
	out := startMerge(t, ctx, a, b)

	for range 3 {
		receive(t, out, "Merge of two inputs that keep sending")
	}

	cancel() // and read nothing more from out
	stopA()  // the inputs stay open, but their senders exit
	stopB()

	if n := goroutinesAfter(before); n > before {
		t.Errorf("%d goroutine(s) still running 1s after ctx was cancelled. "+
			"A goroutine of Merge is probably blocked sending on out, which nobody reads any more, "+
			"or receiving from an input, which nobody sends on any more. "+
			"Do both in a select that also waits on ctx.Done().", n-before)
	}
}

// TestMergeWaitsBeforeClosing calls Merge with a context that is already
// cancelled and inputs that have values ready. A goroutine of Merge can then
// still pick a value and send it, which panics if out is closed by then. That
// takes some luck in each call, so the test makes many calls with many inputs.
func TestMergeWaitsBeforeClosing(t *testing.T) {
	t.Log("If this test ends with \"panic: send on closed channel\", Merge closed out while one of its goroutines " +
		"could still send. Also after ctx is done, wait for all of them before you close out.")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	for range 500 {
		ins := make([]<-chan int, 50)
		for i := range ins {
			ins[i] = from(1, 2, 3)
		}

		collect(t, startMerge(t, ctx, ins...), "Merge with a cancelled context",
			"Close out once all goroutines that send on it have stopped.")
	}
}

func TestFanOutFanIn(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	numbers := Generate(ctx, 100)
	square := func(n int) int { return n * n }

	var stages []<-chan int
	for range 4 {
		stages = append(stages, startMap(t, ctx, numbers, square))
	}

	sum := 0
	for _, v := range collect(t, startMerge(t, ctx, stages...), "Merge of four Map stages", "") {
		sum += v
	}

	if sum != 338350 {
		t.Errorf("sum of squares 1..100 through four Map stages and Merge = %d; want 338350", sum)
	}
}

// startMap calls Map and fails the test if Map does not return at once.
func startMap(t *testing.T, ctx context.Context, in <-chan int, f func(int) int) <-chan int {
	t.Helper()

	return returnsAtOnce(t, "Map", func() <-chan int { return Map(ctx, in, f) })
}

// startMerge calls Merge and fails the test if Merge does not return at once.
func startMerge(t *testing.T, ctx context.Context, ins ...<-chan int) <-chan int {
	t.Helper()

	return returnsAtOnce(t, "Merge", func() <-chan int { return Merge(ctx, ins...) })
}

func returnsAtOnce(t *testing.T, name string, call func() <-chan int) <-chan int {
	t.Helper()

	done := make(chan (<-chan int), 1)

	go func() { done <- call() }()

	select {
	case ch := <-done:
		return ch
	case <-time.After(2 * time.Second):
		t.Fatalf("%s did not return within 2s. It must return the channel at once and do its work in goroutines; "+
			"wait for them and close the channel in another goroutine.", name)

		return nil
	}
}

// endless returns a channel that receives 0, 1, 2, ... and is never closed.
// Its sender ignores any context; it exits when stop is called.
func endless() (ch <-chan int, stop func()) {
	out := make(chan int)
	done := make(chan struct{})

	go func() {
		for i := 0; ; i++ {
			select {
			case out <- i:
			case <-done:
				return
			}
		}
	}()

	return out, sync.OnceFunc(func() { close(done) })
}

// from returns a closed channel that holds values.
func from(values ...int) <-chan int {
	ch := make(chan int, len(values))
	for _, v := range values {
		ch <- v
	}

	close(ch)

	return ch
}

// receive reads one value from ch or fails the test after two seconds.
func receive(t *testing.T, ch <-chan int, what string) {
	t.Helper()

	select {
	case _, ok := <-ch:
		if !ok {
			t.Fatalf("%s: the channel was closed before it sent 3 values", what)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("%s sent nothing within 2s", what)
	}
}

// collect reads ch until it is closed, or fails the test with hint if that
// takes more than two seconds.
func collect(t *testing.T, ch <-chan int, what, hint string) []int {
	t.Helper()

	var got []int

	timeout := time.After(2 * time.Second)

	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}

			got = append(got, v)
		case <-timeout:
			t.Fatalf("%s: the channel was not closed within 2s (received %v). %s", what, got, hint)
		}
	}
}

// settledGoroutines returns the number of goroutines once those that are
// finishing, for example from an earlier test, have exited: it polls until
// two counts 10ms apart agree.
func settledGoroutines() int {
	n := runtime.NumGoroutine()

	for range 100 {
		time.Sleep(10 * time.Millisecond)

		m := runtime.NumGoroutine()
		if m == n {
			return n
		}

		n = m
	}

	return n
}

// goroutinesAfter waits until at most want goroutines exist, polling for up
// to a second, and returns the last count.
func goroutinesAfter(want int) int {
	deadline := time.Now().Add(time.Second)

	for {
		n := runtime.NumGoroutine()
		if n <= want || time.Now().After(deadline) {
			return n
		}

		time.Sleep(10 * time.Millisecond)
	}
}
