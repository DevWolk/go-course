package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, n := range []int{1, 3, 8, 15, 105} {
		fmt.Printf("Convert(%d) = %q\n", n, Convert(n))
	}
}
