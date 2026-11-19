package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, colors := range [][]string{
		{"orange", "orange", "black", "red"},
		{"red", "black", "red", "green"},
		{"violet", "orange", "red", "grey"},
		{"black"},
		{"orange", "orange", "yellow", "black", "brown"},
		{"red", "green", "yellow", "yellow", "brown"},
	} {
		fmt.Printf("Label(%q) = %q\n", colors, Label(colors))
	}
}
