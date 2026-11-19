package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	fmt.Printf("Verse(1) =\n%s\n\n", Verse(1))
	fmt.Printf("Verse(3) =\n%s\n\n", Verse(3))
	fmt.Printf("Verses(1, 2) =\n%s\n\n", Verses(1, 2))
	fmt.Printf("Song() =\n%s\n", Song())
}
