package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, phrase := range []string{"yes", "OMG", "mindblowingly", "Testing,1 2 3, testing.", "Truth is fiction."} {
		fmt.Printf("Atbash(%q) = %q\n", phrase, Atbash(phrase))
	}
}
