package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, n := range []int64{6, 28, 12, 196, 2, 1, 0} {
		c, err := Classify(n)
		fmt.Printf("Classify(%d) = %q, %v\n", n, c, err)
	}
}
