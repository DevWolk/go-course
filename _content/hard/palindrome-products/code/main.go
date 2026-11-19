package main

import "fmt"

// main finds the palindrome products for a few factor ranges from the tests.
func main() {
	for _, r := range [][2]int{{1, 9}, {10, 99}, {1002, 1003}, {10000, 1}} {
		smallest, largest, err := Products(r[0], r[1])
		fmt.Printf("Products(%d, %d) = %+v, %+v, %v\n", r[0], r[1], smallest, largest, err)
	}
}
