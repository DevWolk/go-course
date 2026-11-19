package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	birdsPerDay := []int{3, 0, 5, 1, 0, 4, 1, 0, 3, 4, 3, 0, 8, 0}
	fmt.Printf("birdsPerDay = %v\n", birdsPerDay)
	fmt.Printf("TotalBirdCount(birdsPerDay) = %d\n", TotalBirdCount(birdsPerDay))
	fmt.Printf("BirdsInWeek(birdsPerDay, 1) = %d\n", BirdsInWeek(birdsPerDay, 1))
	fmt.Printf("BirdsInWeek(birdsPerDay, 2) = %d\n", BirdsInWeek(birdsPerDay, 2))
	fmt.Printf("FixBirdCountLog(birdsPerDay) = %v\n", FixBirdCountLog(birdsPerDay))
}
