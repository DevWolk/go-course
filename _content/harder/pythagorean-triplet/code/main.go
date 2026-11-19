package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	fmt.Printf("Range(1, 10) = %v\n", Range(1, 10))
	fmt.Printf("Range(11, 20) = %v\n", Range(11, 20))
	fmt.Printf("Sum(180) = %v\n", Sum(180))
	fmt.Printf("Sum(1000) = %v\n", Sum(1000))
}
