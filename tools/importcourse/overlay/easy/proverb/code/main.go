package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, rhyme := range [][]string{
		{"nail"},
		{"nail", "shoe"},
		{"pin", "gun", "soldier", "battle"},
	} {
		lines := Proverb(rhyme)
		fmt.Printf("len(Proverb(%q)) = %d\n", rhyme, len(lines))
		for _, line := range lines {
			fmt.Printf("  %q\n", line)
		}
	}
}
