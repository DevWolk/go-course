package main

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
)

// Merge returns an iterator over the values of a and b in ascending order.
// a and b must each be in ascending order. A value that is in both appears
// twice. Merge reads a and b only as far as its caller asks for values.
func Merge[V cmp.Ordered](a, b iter.Seq[V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		// TODO: pull from a and b with iter.Pull and yield the smaller value.
	}
}

func main() {
	morning := slices.Values([]string{"06:10 run", "07:30 swim", "11:00 bike"})
	evening := slices.Values([]string{"07:30 swim", "18:45 walk"})

	for event := range Merge(morning, evening) {
		fmt.Println(event)
	}
}
