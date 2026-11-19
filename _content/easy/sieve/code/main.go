package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, limit := range []int{1, 2, 10, 13} {
		fmt.Printf("Sieve(%d) = %v\n", limit, Sieve(limit))
	}
}
