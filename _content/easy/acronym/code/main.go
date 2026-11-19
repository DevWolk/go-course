package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, s := range []string{
		"Portable Network Graphics",
		"Ruby on Rails",
		"Complementary metal-oxide semiconductor",
		"Halley's Comet",
		"The Road _Not_ Taken",
	} {
		fmt.Printf("Abbreviate(%q) = %q\n", s, Abbreviate(s))
	}
}
