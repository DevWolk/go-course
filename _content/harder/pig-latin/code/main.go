package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	inputs := []string{"apple", "pig", "chair", "square", "rhythm", "yellow", "why do squids enjoy xrays"}
	for _, s := range inputs {
		fmt.Printf("Sentence(%q) = %q\n", s, Sentence(s))
	}
}
