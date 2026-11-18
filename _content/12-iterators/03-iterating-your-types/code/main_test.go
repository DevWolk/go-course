package main

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

func newTree(values ...int) *Tree {
	var t Tree
	for _, v := range values {
		t.Insert(v)
	}

	return &t
}

// take calls seq by hand with a yield that returns false on the n-th value.
// It records every value yield receives, including any received after it
// returned false, which a range loop would turn into a panic.
func take(seq iter.Seq[int], n int) []int {
	var got []int

	seq(func(v int) bool {
		got = append(got, v)
		return len(got) < n
	})

	return got
}

var trees = []struct {
	name   string
	values []int // inserted in this order
}{
	{name: "empty tree", values: nil},
	{name: "one value", values: []int{7}},
	{name: "balanced", values: []int{50, 30, 70, 20, 40, 60, 80}},
	{name: "inserted in ascending order", values: []int{1, 2, 3, 4, 5}},
	{name: "inserted in descending order", values: []int{5, 4, 3, 2, 1}},
	{name: "duplicates", values: []int{3, 1, 3, 2, 1}},
}

func TestAll(t *testing.T) {
	for _, tt := range trees {
		t.Run(tt.name, func(t *testing.T) {
			want := slices.Sorted(slices.Values(tt.values))

			got := take(newTree(tt.values...).All(), len(tt.values)+1)
			if !slices.Equal(got, want) {
				t.Errorf("tree of %v: All yielded %v; want %v (every value, ascending)", tt.values, got, want)
			}
		})
	}
}

func TestBackward(t *testing.T) {
	for _, tt := range trees {
		t.Run(tt.name, func(t *testing.T) {
			want := slices.Sorted(slices.Values(tt.values))
			slices.Reverse(want)

			got := take(newTree(tt.values...).Backward(), len(tt.values)+1)
			if !slices.Equal(got, want) {
				t.Errorf("tree of %v: Backward yielded %v; want %v (every value, descending)", tt.values, got, want)
			}
		})
	}
}

// TestStopEarly stops after each possible number of values and checks that
// the iterator calls yield no more after it returned false.
func TestStopEarly(t *testing.T) {
	values := []int{50, 30, 70, 20, 40, 60, 80, 10, 90}
	ascending := slices.Sorted(slices.Values(values))
	descending := slices.Clone(ascending)
	slices.Reverse(descending)

	iterators := []struct {
		name string
		seq  func(*Tree) iter.Seq[int]
		want []int
	}{
		{name: "All", seq: (*Tree).All, want: ascending},
		{name: "Backward", seq: (*Tree).Backward, want: descending},
	}

	for _, it := range iterators {
		for n := 1; n <= len(values); n++ {
			t.Run(fmt.Sprintf("%s stops after %d", it.name, n), func(t *testing.T) {
				got := take(it.seq(newTree(values...)), n)

				switch {
				case len(got) > n:
					t.Errorf("yield returned false after %d values, but %s went on and yielded %v. "+
						"Return as soon as yield returns false, and make the recursive walk pass that false up to every caller.",
						n, it.name, got[n:])
				case !slices.Equal(got, it.want[:n]):
					t.Errorf("%s yielded %v before stopping; want %v", it.name, got, it.want[:n])
				}
			})
		}
	}
}

func TestZeroTree(t *testing.T) {
	var tree Tree

	if got := take(tree.All(), 1); len(got) != 0 {
		t.Errorf("the zero Tree: All yielded %v; want nothing", got)
	}

	if got := take(tree.Backward(), 1); len(got) != 0 {
		t.Errorf("the zero Tree: Backward yielded %v; want nothing", got)
	}
}
