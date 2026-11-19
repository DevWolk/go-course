package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, display := range []int{0, 16, 89, 2000000000} {
		fmt.Printf("EggCount(%d) = %d\n", display, EggCount(display))
	}
}
