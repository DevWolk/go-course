package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Colors() = %q\n", Colors())
	for _, color := range []string{"black", "orange", "white"} {
		fmt.Printf("ColorCode(%q) = %d\n", color, ColorCode(color))
	}
}
