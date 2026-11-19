package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, n := range []int{1, 16, 12, 1000000, 0, -15} {
		steps, err := CollatzConjecture(n)
		fmt.Printf("CollatzConjecture(%d) = %d, %v\n", n, steps, err)
	}
}
