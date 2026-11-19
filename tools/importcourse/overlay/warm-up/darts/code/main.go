package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Score(-9, 9) = %d\n", Score(-9, 9))
	fmt.Printf("Score(0, 10) = %d\n", Score(0, 10))
	fmt.Printf("Score(-5, 0) = %d\n", Score(-5, 0))
	fmt.Printf("Score(0, -1) = %d\n", Score(0, -1))
	fmt.Printf("Score(0.7, 0.7) = %d\n", Score(0.7, 0.7))
	fmt.Printf("Score(-7, 7) = %d\n", Score(-7, 7))
}
