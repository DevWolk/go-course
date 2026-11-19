package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("RemainingOvenTime(15) = %d\n", RemainingOvenTime(15))
	fmt.Printf("RemainingOvenTime(30) = %d\n", RemainingOvenTime(30))
	fmt.Printf("PreparationTime(1) = %d\n", PreparationTime(1))
	fmt.Printf("PreparationTime(4) = %d\n", PreparationTime(4))
	fmt.Printf("ElapsedTime(1, 30) = %d\n", ElapsedTime(1, 30))
	fmt.Printf("ElapsedTime(4, 8) = %d\n", ElapsedTime(4, 8))
}
