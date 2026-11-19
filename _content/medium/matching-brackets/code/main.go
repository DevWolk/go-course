package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, input := range []string{
		"{[]}",
		"{ }",
		"([{}({}[])])",
		"{[)][]}",
		"[({]})",
		"[[",
	} {
		fmt.Printf("Bracket(%q) = %t\n", input, Bracket(input))
	}
}
