package main

import (
	"lesson/tree"
	"slices"
	"testing"
	"time"
)

// waitLimit bounds every wait for Walk or Same, so a deadlock fails the test
// instead of hanging it.
const waitLimit = 5 * time.Second

func TestWalk(t *testing.T) {
	for k := 1; k <= 3; k++ {
		tr := tree.New(k)
		if got, want := walkValues(t, tr, 10), multiples(k); !slices.Equal(got, want) {
			t.Errorf("Walk(%v, ch) sent %v, want %v", tr, got, want)
		}
	}

	// The same values in trees of different shapes.
	for _, order := range [][]int{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
		{5, 3, 8, 1, 4, 7, 9, 2, 6, 10},
	} {
		tr := treeOf(order...)
		if got, want := walkValues(t, tr, 10), multiples(1); !slices.Equal(got, want) {
			t.Errorf("Walk(%v, ch) sent %v, want %v", tr, got, want)
		}
	}
}

func TestSame(t *testing.T) {
	tests := []struct {
		t1, t2 *tree.Tree
		want   bool
	}{
		{tree.New(1), tree.New(1), true},
		{tree.New(1), tree.New(2), false},
		{tree.New(2), tree.New(2), true},
		{tree.New(3), tree.New(1), false},
		{treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), treeOf(10, 9, 8, 7, 6, 5, 4, 3, 2, 1), true},
		{treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 11), false},
		{treeOf(5, 3, 8, 1, 4, 7, 9, 2, 6, 10), treeOf(5, 3, 8, 0, 4, 7, 9, 2, 6, 10), false},
		// Trees with fewer and more than 10 values, and of different sizes.
		{treeOf(1, 2, 3), treeOf(3, 1, 2), true},
		{treeOf(1, 2, 3), treeOf(1, 2, 3, 4), false},
		{treeOf(-2, -1, 0), treeOf(-2, -1), false},
		{treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11), treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12), false},
		{treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11), treeOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), false},
	}

	for _, tt := range tests {
		if got := callSame(t, tt.t1, tt.t2); got != tt.want {
			t.Errorf("Same(%v, %v) = %v, want %v", tt.t1, tt.t2, got, tt.want)
		}
	}
}

// walkValues starts Walk(tr, ch) in a goroutine, as the lesson does, and receives
// n values from ch. Walk may close ch afterwards but must not send more.
func walkValues(t *testing.T, tr *tree.Tree, n int) []int {
	t.Helper()

	ch := make(chan int)

	go Walk(tr, ch)

	var got []int

	for len(got) < n {
		select {
		case v, ok := <-ch:
			if !ok {
				t.Fatalf("Walk(%v, ch) sent %v and closed ch, want %d values", tr, got, n)
			}

			got = append(got, v)
		case <-time.After(waitLimit):
			t.Fatalf("Walk(%v, ch) sent %v and then nothing for %v, want %d values", tr, got, waitLimit, n)
		}
	}

	select {
	case v, ok := <-ch:
		if ok {
			t.Fatalf("Walk(%v, ch) sent %v and then an extra value %d", tr, got, v)
		}
	case <-time.After(50 * time.Millisecond):
	}

	return got
}

// callSame calls Same(t1, t2) and stops the test if it does not return in time.
func callSame(t *testing.T, t1, t2 *tree.Tree) bool {
	t.Helper()

	result := make(chan bool, 1)

	go func() { result <- Same(t1, t2) }()

	select {
	case r := <-result:
		return r
	case <-time.After(waitLimit):
		t.Fatalf("Same(%v, %v) did not return within %v: does it wait for a value nobody sends? Trees can hold any number of values, so Walk has to close ch after the last one", t1, t2, waitLimit)
		return false
	}
}

// multiples returns k, 2k, ..., 10k: the values tree.New(k) holds.
func multiples(k int) []int {
	values := make([]int, 10)
	for i := range values {
		values[i] = (i + 1) * k
	}

	return values
}

// treeOf returns a sorted binary tree that holds values, inserted in order.
func treeOf(values ...int) *tree.Tree {
	var root *tree.Tree

	for _, v := range values {
		p := &root
		for *p != nil {
			if v < (*p).Value {
				p = &(*p).Left
			} else {
				p = &(*p).Right
			}
		}

		*p = &tree.Tree{Value: v}
	}

	return root
}
