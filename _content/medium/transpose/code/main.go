package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	inputs := [][]string{
		{"A1"},
		{"ABC", "123"},
		{"The first line.", "The second line."},
		{"T", "EE", "AAA", "SSSS"},
		{"11", "2", "3333", "444"},
	}
	for _, in := range inputs {
		fmt.Printf("Transpose(%q) = %q\n", in, Transpose(in))
	}
}
