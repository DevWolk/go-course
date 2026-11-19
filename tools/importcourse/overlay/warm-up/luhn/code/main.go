package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, id := range []string{"0", "059", "055 444 285", "055 444 286", "8273 1232 7352 0569", "055-444-285"} {
		fmt.Printf("Valid(%q) = %t\n", id, Valid(id))
	}
}
