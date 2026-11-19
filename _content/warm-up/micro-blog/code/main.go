package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, phrase := range []string{"Hi", "Hello there", "Bärteppich", "∅⊊ℕ⊊ℤ⊊ℚ⊊ℝ⊊ℂ", "Fly 🛫"} {
		fmt.Printf("Truncate(%q) = %q\n", phrase, Truncate(phrase))
	}
}
