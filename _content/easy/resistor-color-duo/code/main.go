package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, colors := range [][]string{
		{"brown", "black"},
		{"blue", "grey"},
		{"yellow", "violet"},
		{"green", "brown", "orange"},
		{"black", "brown"},
	} {
		fmt.Printf("Value(%q) = %d\n", colors, Value(colors))
	}
}
