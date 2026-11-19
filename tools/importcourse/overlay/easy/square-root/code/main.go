package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, n := range []int{1, 4, 25, 196, 65025} {
		root, err := SquareRoot(n)
		fmt.Printf("SquareRoot(%d) = %d, %v\n", n, root, err)
	}
}
