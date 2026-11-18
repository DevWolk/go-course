package main

import (
	"iter"
	"slices"
	"strconv"
	"testing"
)

// counter is a source of the numbers 1..n that counts how many it produced.
type counter struct {
	n        int
	produced int
}

func (c *counter) seq() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= c.n; i++ {
			c.produced++
			if !yield(i) {
				return
			}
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

// takeRecover is take that also returns the value of a panic, if one happens.
func takeRecover[V any](seq iter.Seq[V], n int) (got []V, panicked any) {
	defer func() { panicked = recover() }()

	return take(seq, n), nil
}

func isEven(v int) bool { return v%2 == 0 }
func double(v int) int  { return v * 2 }

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		n    int // the source yields 1..n
		keep func(int) bool
		want []int
	}{
		{name: "even numbers", n: 10, keep: isEven, want: []int{2, 4, 6, 8, 10}},
		{name: "keep all", n: 3, keep: func(int) bool { return true }, want: []int{1, 2, 3}},
		{name: "keep none", n: 3, keep: func(int) bool { return false }, want: nil},
		{name: "empty source", n: 0, keep: isEven, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := &counter{n: tt.n}

			got := take(Filter(src.seq(), tt.keep), tt.n+1)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Filter over 1..%d yielded %v; want %v", tt.n, got, tt.want)
			}
		})
	}
}

func TestMap(t *testing.T) {
	src := &counter{n: 4}

	got := take(Map(src.seq(), double), 10)
	if want := []int{2, 4, 6, 8}; !slices.Equal(got, want) {
		t.Errorf("Map(1..4, double) yielded %v; want %v", got, want)
	}

	src = &counter{n: 4}
	square := func(v int) string { return strconv.Itoa(v * v) }

	gotStrings := take(Map(src.seq(), square), 10)
	if want := []string{"1", "4", "9", "16"}; !slices.Equal(gotStrings, want) {
		t.Errorf("Map(1..4, square as string) yielded %q; want %q", gotStrings, want)
	}

	src = &counter{n: 0}
	if got := take(Map(src.seq(), double), 10); len(got) != 0 {
		t.Errorf("Map over an empty source yielded %v; want nothing", got)
	}
}

// TestStopEarly checks that an adapter stops when its caller stops, and stops
// reading its source too.
func TestStopEarly(t *testing.T) {
	tests := []struct {
		name         string
		build        func(iter.Seq[int]) iter.Seq[int]
		take         int
		want         []int
		wantProduced int // values the source must produce, no more
	}{
		{
			name:  "Filter",
			build: func(s iter.Seq[int]) iter.Seq[int] { return Filter(s, isEven) },
			take:  3, want: []int{2, 4, 6}, wantProduced: 6,
		},
		{
			name:  "Map",
			build: func(s iter.Seq[int]) iter.Seq[int] { return Map(s, double) },
			take:  3, want: []int{2, 4, 6}, wantProduced: 3,
		},
		{
			name:  "Map over Filter",
			build: func(s iter.Seq[int]) iter.Seq[int] { return Map(Filter(s, isEven), double) },
			take:  2, want: []int{4, 8}, wantProduced: 4,
		},
		{
			name:  "Filter over Map",
			build: func(s iter.Seq[int]) iter.Seq[int] { return Filter(Map(s, double), func(v int) bool { return v > 10 }) },
			take:  2, want: []int{12, 14}, wantProduced: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := &counter{n: 1000}

			got, panicked := takeRecover(tt.build(src.seq()), tt.take)

			switch {
			case panicked != nil:
				t.Fatalf("%s panicked: %v. One adapter went on calling yield after it returned false, "+
					"and the range loop in the other adapter caught that. Return as soon as yield returns false.",
					tt.name, panicked)
			case len(got) > tt.take:
				t.Errorf("yield returned false after %d values, but %s went on and yielded %d more, starting with %v. "+
					"Return as soon as yield returns false.",
					tt.take, tt.name, len(got)-tt.take, got[tt.take:min(len(got), tt.take+3)])
			case !slices.Equal(got, tt.want):
				t.Errorf("%s yielded %v before stopping; want %v", tt.name, got, tt.want)
			}

			if len(got) > 0 && src.produced != tt.wantProduced {
				t.Errorf("to give %v, %s read %d values from its source; want %d. "+
					"Read the source with a range loop and return from it as soon as yield returns false.",
					tt.want, tt.name, src.produced, tt.wantProduced)
			}
		})
	}
}

// TestLazy checks that building an adapter does not read its source: the work
// starts when someone ranges over the result.
func TestLazy(t *testing.T) {
	src := &counter{n: 10}
	calls := 0

	Filter(src.seq(), func(int) bool { calls++; return true })
	Map(src.seq(), func(v int) int { calls++; return v })

	if src.produced != 0 || calls != 0 {
		t.Errorf("Filter and Map read %d values and called their function %d times before anyone ranged over them; "+
			"want 0. Do the work inside the function you return.", src.produced, calls)
	}
}
