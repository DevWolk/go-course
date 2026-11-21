package main

import "fmt"

// List represents a singly-linked list that holds
// values of any type.
type List[T any] struct {
	next *List[T]
	val  T
}

// Push returns a list with v in front of l. T is inferred from v.
func Push[T any](l *List[T], v T) *List[T] {
	return &List[T]{next: l, val: v}
}

func main() {
	// A generic type always needs its type argument: *List[string].
	var words *List[string]
	for _, w := range []string{"c", "b", "a"} {
		words = Push(words, w)
	}

	for n := words; n != nil; n = n.next {
		fmt.Println(n.val)
	}
}
