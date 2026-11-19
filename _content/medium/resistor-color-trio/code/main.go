package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	inputs := [][]string{
		{"orange", "orange", "black"},
		{"red", "black", "red"},
		{"blue", "violet", "blue"},
		{"white", "white", "white"},
		{"blue", "green", "yellow", "orange"},
	}
	for _, colors := range inputs {
		fmt.Printf("Label(%q) = %q\n", colors, Label(colors))
	}
}
