package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, text := range []string{
		"A",
		"@1,%!",
		"This is fun!",
		"Chill out.",
		"If man was meant to stay on the ground, god would have given us roots.",
	} {
		fmt.Printf("Encode(%q) = %q\n", text, Encode(text))
	}
}
