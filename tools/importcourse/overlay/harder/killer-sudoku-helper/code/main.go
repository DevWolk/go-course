package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, cage := range []struct {
		sum, size int
		exclude   []int
	}{
		{5, 1, []int{}},
		{7, 3, []int{}},
		{45, 9, []int{}},
		{10, 2, []int{}},
		{10, 2, []int{1, 4}},
	} {
		fmt.Printf("Combinations(%d, %d, %v) = %v\n", cage.sum, cage.size, cage.exclude, Combinations(cage.sum, cage.size, cage.exclude))
	}
}
