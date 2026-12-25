package main

import (
	"slices"
	"testing"
)

// withRoom returns values in a slice that has spare capacity, and the whole
// array behind it, where the spare elements are 0.
func withRoom(values ...int) (s, array []int) {
	array = make([]int, len(values)+3)
	copy(array, values)

	return array[:len(values)], array
}

func TestFork(t *testing.T) {
	for _, values := range [][]int{{1, 2}, {}, {7}} {
		path, array := withRoom(values...)
		before := slices.Clone(array)
		wantA, wantB := slices.Concat(values, []int{3}), slices.Concat(values, []int{4})

		withA, withB := Fork(path, 3, 4)
		if !slices.Equal(withA, wantA) || !slices.Equal(withB, wantB) {
			t.Errorf("Fork(%v, 3, 4) = %v, %v, want %v, %v (path has spare capacity: copy it before you append)", values, withA, withB, wantA, wantB)
			continue
		}

		if !slices.Equal(array, before) {
			t.Errorf("Fork(%v, 3, 4) wrote into the array of path: it was %v and is now %v", values, before, array)
		}

		withA[0] = 100
		if !slices.Equal(withB, wantB) {
			t.Errorf("Fork(%v, 3, 4): changing the first result changed the second one to %v", values, withB)
		}
	}
}

func TestForkWithoutRoom(t *testing.T) {
	path := []int{1, 2}

	withA, withB := Fork(path, 3, 4)
	if wantA, wantB := []int{1, 2, 3}, []int{1, 2, 4}; !slices.Equal(withA, wantA) || !slices.Equal(withB, wantB) {
		t.Errorf("Fork([1 2], 3, 4) = %v, %v, want %v, %v", withA, withB, wantA, wantB)
	}
}

func TestWithout(t *testing.T) {
	tests := []struct {
		i    int
		want []int
	}{
		{0, []int{20, 30, 40}},
		{1, []int{10, 30, 40}},
		{3, []int{10, 20, 30}},
	}

	for _, tt := range tests {
		s := []int{10, 20, 30, 40}

		got := Without(s, tt.i)
		if !slices.Equal(got, tt.want) {
			t.Errorf("Without([10 20 30 40], %d) = %v, want %v", tt.i, got, tt.want)
		}

		if want := []int{10, 20, 30, 40}; !slices.Equal(s, want) {
			t.Errorf("Without(s, %d) changed s from %v to %v: build the result in a new slice", tt.i, want, s)
			continue
		}

		if len(got) > 0 {
			got[0] = 100
		}

		if want := []int{10, 20, 30, 40}; !slices.Equal(s, want) {
			t.Errorf("Without(s, %d) returned a slice that shares its array with s: changing the result changed s to %v", tt.i, s)
		}
	}
}

func TestSplitAt(t *testing.T) {
	for i := range 5 {
		s := []int{1, 2, 3, 4}

		left, right := SplitAt(s, i)
		if !slices.Equal(left, []int{1, 2, 3, 4}[:i]) || !slices.Equal(right, []int{1, 2, 3, 4}[i:]) {
			t.Errorf("SplitAt([1 2 3 4], %d) = %v, %v, want %v, %v", i, left, right, []int{1, 2, 3, 4}[:i], []int{1, 2, 3, 4}[i:])
			continue
		}

		before := slices.Clone(right)

		_ = append(left, 99)
		if !slices.Equal(right, before) {
			t.Errorf("left, right := SplitAt([1 2 3 4], %d): append(left, 99) changed right from %v to %v; give left no spare capacity", i, before, right)
		}
	}
}
