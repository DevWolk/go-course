package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, n := range []int64{1, 2, 9, 12, 901255, 93819012551} {
		fmt.Printf("Factors(%d) = %v\n", n, Factors(n))
	}
}
