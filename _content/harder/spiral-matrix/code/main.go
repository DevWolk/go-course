package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, size := range []int{0, 1, 2, 3, 4} {
		fmt.Printf("SpiralMatrix(%d) = %v\n", size, SpiralMatrix(size))
	}
}
