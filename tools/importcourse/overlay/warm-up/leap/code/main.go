package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, year := range []int{2015, 1996, 1900, 2100, 2000} {
		fmt.Printf("IsLeapYear(%d) = %t\n", year, IsLeapYear(year))
	}
}
