package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("CalculateWorkingCarsPerHour(221, 100) = %v\n", CalculateWorkingCarsPerHour(221, 100))
	fmt.Printf("CalculateWorkingCarsPerHour(6824, 20.5) = %v\n", CalculateWorkingCarsPerHour(6824, 20.5))
	fmt.Printf("CalculateWorkingCarsPerMinute(426, 80) = %d\n", CalculateWorkingCarsPerMinute(426, 80))
	fmt.Printf("CalculateWorkingCarsPerMinute(6824, 20.5) = %d\n", CalculateWorkingCarsPerMinute(6824, 20.5))
	fmt.Printf("CalculateCost(1) = %d\n", CalculateCost(1))
	fmt.Printf("CalculateCost(10) = %d\n", CalculateCost(10))
	fmt.Printf("CalculateCost(37) = %d\n", CalculateCost(37))
}
