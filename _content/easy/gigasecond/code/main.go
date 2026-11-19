package main

import (
	"fmt"
	"time"
)

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, t := range []time.Time{
		time.Date(2011, time.April, 25, 0, 0, 0, 0, time.UTC),
		time.Date(1977, time.June, 13, 0, 0, 0, 0, time.UTC),
		time.Date(2015, time.January, 24, 22, 0, 0, 0, time.UTC),
		time.Date(2015, time.January, 24, 23, 59, 59, 0, time.UTC),
	} {
		fmt.Printf("AddGigasecond(%s) = %s\n", t.Format(time.DateTime), AddGigasecond(t).Format(time.DateTime))
	}
}
