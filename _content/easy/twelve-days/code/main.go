package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	fmt.Printf("Verse(1) = %q\n", Verse(1))
	fmt.Printf("Verse(2) = %q\n", Verse(2))
	fmt.Printf("Verse(3) = %q\n", Verse(3))
	fmt.Printf("Song() =\n%s\n", Song())
}
