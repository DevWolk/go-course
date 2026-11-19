package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	inputs := [][][]int{
		{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}},
		{{1, 0, 1}, {1, 0, 1}, {1, 0, 1}},
		{{1, 1, 0}, {0, 0, 0}, {1, 0, 0}},
		{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}},
	}
	for _, m := range inputs {
		fmt.Printf("Tick(%v) = %v\n", m, Tick(m))
	}
}
