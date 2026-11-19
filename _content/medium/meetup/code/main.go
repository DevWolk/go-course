package main

import (
	"fmt"
	"time"
)

// main calls the exercise's function on a few inputs from its tests.
func main() {
	fmt.Printf("Day(First, Monday, March, 2013) = %d\n", Day(First, time.Monday, time.March, 2013))
	fmt.Printf("Day(Teenth, Monday, May, 2013) = %d\n", Day(Teenth, time.Monday, time.May, 2013))
	fmt.Printf("Day(Fourth, Tuesday, May, 2013) = %d\n", Day(Fourth, time.Tuesday, time.May, 2013))
	fmt.Printf("Day(Last, Monday, March, 2013) = %d\n", Day(Last, time.Monday, time.March, 2013))
}
