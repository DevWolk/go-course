package main

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

// source yields its values and records how many it produced, whether its
// function started, and whether it returned.
type source[V any] struct {
	name     string
	values   []V
	produced int
	started  bool
	finished bool
}

func (s *source[V]) seq() iter.Seq[V] {
	return func(yield func(V) bool) {
		s.started = true
		defer func() { s.finished = true }()

		for _, v := range s.values {
			s.produced++
			if !yield(v) {
				return
			}
		}
	}
}

// checkFinished reports a source whose function started but did not return:
// its pull iterator was never stopped.
func checkFinished[V any](t *testing.T, sources ...*source[V]) {
	t.Helper()

	for _, s := range sources {
		if s.started && !s.finished {
			t.Errorf("source %s started but its function has not returned. "+
				"Call stop for every iter.Pull before Merge returns; defer stop() right after iter.Pull does that.", s.name)
		}
	}
}

// take calls seq by hand with a yield that returns false on the n-th value.
// It records every value yield receives, including any received after it
// returned false, which a range loop would turn into a panic.
func take[V any](seq iter.Seq[V], n int) []V {
	var got []V

	seq(func(v V) bool {
		got = append(got, v)
		return len(got) < n
	})

	return got
}

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{name: "both empty", a: nil, b: nil, want: nil},
		{name: "a empty", a: nil, b: []int{1, 2}, want: []int{1, 2}},
		{name: "b empty", a: []int{1, 2}, b: nil, want: []int{1, 2}},
		{name: "interleaved", a: []int{1, 4, 6}, b: []int{2, 3, 7}, want: []int{1, 2, 3, 4, 6, 7}},
		{name: "a before b", a: []int{1, 2}, b: []int{3, 4}, want: []int{1, 2, 3, 4}},
		{name: "b before a", a: []int{5, 6}, b: []int{1, 2}, want: []int{1, 2, 5, 6}},
		{name: "different lengths", a: []int{3}, b: []int{1, 2, 4, 5, 6}, want: []int{1, 2, 3, 4, 5, 6}},
		{name: "values in both", a: []int{1, 2, 2}, b: []int{2, 3}, want: []int{1, 2, 2, 2, 3}},
		{name: "negative numbers", a: []int{-5, 0}, b: []int{-7, -1}, want: []int{-7, -5, -1, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &source[int]{name: "a", values: tt.a}
			b := &source[int]{name: "b", values: tt.b}

			got := take(Merge(a.seq(), b.seq()), len(tt.a)+len(tt.b)+1)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Merge(%v, %v) yielded %v; want %v", tt.a, tt.b, got, tt.want)
			}

			checkFinished(t, a, b)
		})
	}
}

func TestMergeStrings(t *testing.T) {
	a := &source[string]{name: "a", values: []string{"apple", "kiwi"}}
	b := &source[string]{name: "b", values: []string{"fig", "pear"}}

	got := take(Merge(a.seq(), b.seq()), 5)
	if want := []string{"apple", "fig", "kiwi", "pear"}; !slices.Equal(got, want) {
		t.Errorf("Merge(%q, %q) yielded %q; want %q", a.values, b.values, got, want)
	}

	checkFinished(t, a, b)
}

// TestStopEarly merges two long sequences, stops after a few values and checks
// that Merge stopped, read only what it needed and stopped both inputs.
func TestStopEarly(t *testing.T) {
	var evens, odds []int
	for i := range 1000 {
		evens = append(evens, 2*i)
		odds = append(odds, 2*i+1)
	}

	for _, n := range []int{1, 2, 5} {
		t.Run(fmt.Sprintf("stop after %d", n), func(t *testing.T) {
			a := &source[int]{name: "a", values: evens}
			b := &source[int]{name: "b", values: odds}

			got := take(Merge(a.seq(), b.seq()), n)

			want := make([]int, n)
			for i := range n {
				want[i] = i
			}

			switch {
			case len(got) > n:
				t.Errorf("yield returned false after %d values, but Merge went on and yielded %d more, starting with %v. "+
					"Return as soon as yield returns false.", n, len(got)-n, got[n:min(len(got), n+3)])
			case !slices.Equal(got, want):
				t.Errorf("merging evens and odds, Merge yielded %v before stopping; want %v", got, want)
			}

			if produced := a.produced + b.produced; produced > n+2 {
				t.Errorf("to give the first %d, Merge read %d values from its inputs; want at most %d. "+
					"Read one value ahead from each input with iter.Pull instead of collecting them.", n, produced, n+2)
			}

			checkFinished(t, a, b)
		})
	}
}

// TestLazy checks that Merge itself starts neither input.
func TestLazy(t *testing.T) {
	a := &source[int]{name: "a", values: []int{1}}
	b := &source[int]{name: "b", values: []int{2}}

	Merge(a.seq(), b.seq())

	if a.started || b.started {
		t.Error("calling Merge started its inputs before any loop ran; want neither started. " +
			"Call iter.Pull inside the function you return.")
	}
}
