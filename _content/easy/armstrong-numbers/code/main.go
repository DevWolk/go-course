package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, n := range []int{5, 10, 153, 9474, 9475} {
		fmt.Printf("IsNumber(%d) = %t\n", n, IsNumber(n))
	}
}
