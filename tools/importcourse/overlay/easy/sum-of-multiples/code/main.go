package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	fmt.Printf("SumMultiples(4, 3, 5) = %d\n", SumMultiples(4, 3, 5))
	fmt.Printf("SumMultiples(10, 3, 5) = %d\n", SumMultiples(10, 3, 5))
	fmt.Printf("SumMultiples(20, 7, 13, 17) = %d\n", SumMultiples(20, 7, 13, 17))
	fmt.Printf("SumMultiples(15, 4, 6) = %d\n", SumMultiples(15, 4, 6))
	fmt.Printf("SumMultiples(4, 3, 0) = %d\n", SumMultiples(4, 3, 0))
	fmt.Printf("SumMultiples(10000) = %d\n", SumMultiples(10000))
}
