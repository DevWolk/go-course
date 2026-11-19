package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, word := range []string{"a", "f", "zoo", "quirky", "OxyphenButazone"} {
		fmt.Printf("Score(%q) = %d\n", word, Score(word))
	}
}
