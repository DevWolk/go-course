package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, square := range []int{1, 2, 16, 64, 0, 65} {
		grains, err := Square(square)
		fmt.Printf("Square(%d) = %d, %v\n", square, grains, err)
	}
	fmt.Printf("Total() = %d\n", Total())
}
