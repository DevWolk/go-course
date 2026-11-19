package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, rows := range []int{0, 1, 3, 5} {
		fmt.Printf("Triangle(%d) = %v\n", rows, Triangle(rows))
	}
}
