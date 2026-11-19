package main

import "fmt"

// main calls the exercise's function on a few gardens from its tests.
func main() {
	for _, garden := range [][]string{
		{" * * "},
		{"   ", " * ", "   "},
		{"  *  ", "  *  ", "*****", "  *  ", "  *  "},
	} {
		fmt.Printf("Annotate(%q) =\n", garden)
		for _, row := range Annotate(garden) {
			fmt.Printf("  %q\n", row)
		}
	}
}
