package main

import (
	"fmt"
	"slices"
)

// Fork returns two new slices: path followed by a, and path followed by b.
func Fork(path []int, a, b int) (withA, withB []int) {
	withA = append(slices.Clone(path), a)
	withB = append(slices.Clone(path), b)
	return withA, withB
}

// Without returns a new slice with the elements of s except s[i].
// It does not change s.
func Without(s []int, i int) []int {
	result := make([]int, 0, len(s)-1)
	result = append(result, s[:i]...)
	return append(result, s[i+1:]...)
}

// SplitAt returns the first i elements of s and the rest. Appending to left
// does not change right.
func SplitAt(s []int, i int) (left, right []int) {
	return s[:i:i], s[i:]
}

func main() {
	path := make([]int, 2, 4) // room for two more elements
	path[0], path[1] = 1, 2
	fmt.Println(Fork(path, 3, 4))

	s := []int{10, 20, 30, 40}
	fmt.Println(Without(s, 1), s)

	left, right := SplitAt([]int{1, 2, 3, 4}, 2)
	left = append(left, 99)
	fmt.Println(left, right)
}
