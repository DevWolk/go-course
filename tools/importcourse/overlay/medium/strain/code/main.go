package main

import (
	"fmt"
	"slices"
	"strings"
)

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	ints := []int{1, 2, 3}
	odd := func(x int) bool { return x%2 == 1 }
	fmt.Printf("Keep(%v, odd) = %v\n", ints, Keep(ints, odd))
	fmt.Printf("Discard(%v, odd) = %v\n", ints, Discard(ints, odd))

	words := []string{"apple", "zebra", "banana", "zombies", "cherimoya", "zealot"}
	startsWithZ := func(s string) bool { return strings.HasPrefix(s, "z") }
	fmt.Printf("Keep(%q, startsWithZ) = %q\n", words, Keep(words, startsWithZ))
	fmt.Printf("Discard(%q, startsWithZ) = %q\n", words, Discard(words, startsWithZ))

	lists := [][]int{{1, 2, 3}, {5, 5, 5}, {5, 1, 2}, {2, 1, 2}}
	hasFive := func(x []int) bool { return slices.Contains(x, 5) }
	fmt.Printf("Keep(%v, hasFive) = %v\n", lists, Keep(lists, hasFive))
}
