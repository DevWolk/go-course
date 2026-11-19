package main

import (
	"cmp"
	"fmt"
)

// Set is a set of values of type T. The zero value is an empty set ready to
// use, so a Set can be declared with var or embedded in a struct.
type Set[T comparable] struct {
	items map[T]struct{}
}

// New returns a set that holds items.
func New[T comparable](items ...T) *Set[T] {
	s := &Set[T]{}
	// TODO: add the items

	return s
}

// Add puts v into the set. Adding a value twice keeps one copy.
func (s *Set[T]) Add(v T) {
	// TODO: create the map on first use, then store v
}

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	return false // TODO
}

// Len returns the number of values in the set.
func (s *Set[T]) Len() int {
	return 0 // TODO
}

// Map returns a new set holding f(v) for every value v of s. It is a generic
// method: U is its own type parameter.
func (s *Set[T]) Map[U comparable](f func(T) U) *Set[U] {
	return New[U]() // TODO: add f(v) for every value
}

// Sorted returns the values of s in ascending order, in a new slice.
// It is a function, not a method: a method of Set[T] cannot require more of
// T than comparable.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	return nil // TODO: collect the values and sort them
}

func main() {
	tags := New("run", "bike", "run", "swim")
	fmt.Println(tags.Len(), tags.Has("bike"), tags.Has("row"))
	fmt.Println(Sorted(tags))
	fmt.Println(Sorted(tags.Map(func(tag string) int { return len(tag) })))

	// No arguments, so T cannot be inferred: write it.
	empty := New[int]()
	fmt.Println(empty.Len(), Sorted(empty))

	// The zero value works too.
	var seen Set[int]
	for _, n := range []int{3, 1, 3, 2, 1} {
		seen.Add(n)
	}

	fmt.Println(seen.Len(), Sorted(&seen))
}
