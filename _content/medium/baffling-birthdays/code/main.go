package main

import (
	"fmt"
	"time"
)

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	sameDay := []time.Time{
		time.Date(1999, time.October, 23, 0, 0, 0, 0, time.UTC),
		time.Date(1988, time.October, 23, 0, 0, 0, 0, time.UTC),
	}
	fmt.Printf("SharedBirthday(1999-10-23, 1988-10-23) = %t\n", SharedBirthday(sameDay))

	sameMonth := []time.Time{
		time.Date(2012, time.May, 9, 0, 0, 0, 0, time.UTC),
		time.Date(2012, time.May, 17, 0, 0, 0, 0, time.UTC),
	}
	fmt.Printf("SharedBirthday(2012-05-09, 2012-05-17) = %t\n", SharedBirthday(sameMonth))

	fmt.Println("RandomBirthdates(3) =")
	for _, date := range RandomBirthdates(3) {
		fmt.Println(" ", date.Format(time.DateOnly))
	}

	fmt.Printf("EstimatedProbability(10) = %.2f\n", EstimatedProbability(10))
	fmt.Printf("EstimatedProbability(23) = %.2f\n", EstimatedProbability(23))
}
