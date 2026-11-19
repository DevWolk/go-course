package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, n := range []int{1, 2, 6, 0} {
		prime, err := Nth(n)
		fmt.Printf("Nth(%d) = %d, %v\n", n, prime, err)
	}
}
