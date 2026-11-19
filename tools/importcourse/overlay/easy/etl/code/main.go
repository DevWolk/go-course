package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, in := range []map[int][]string{
		{1: {"A"}},
		{1: {"A", "E", "I", "O", "U"}},
		{1: {"A", "E"}, 2: {"D", "G"}},
	} {
		fmt.Printf("Transform(%v) = %v\n", in, Transform(in))
	}
}
