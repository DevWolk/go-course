package main

import "fmt"

// Fork returns two new slices: path followed by a, and path followed by b.
func Fork(path []int, a, b int) (withA, withB []int) {
	// TODO: appending twice to path can give two slices with the same array.
	withA = append(path, a)
	withB = append(path, b)
	return withA, withB
}

// Without returns a new slice with the elements of s except s[i].
// It does not change s.
func Without(s []int, i int) []int {
	// TODO: this moves elements inside the array of s.
	return append(s[:i], s[i+1:]...)
}

// SplitAt returns the first i elements of s and the rest. Appending to left
// does not change right.
func SplitAt(s []int, i int) (left, right []int) {
	// TODO: appending to left writes over the start of right.
	return s[:i], s[i:]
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
