package main

import "fmt"

// main makes change for a few targets from the tests.
func main() {
	for _, tc := range []struct {
		coins  []int
		target int
	}{
		{[]int{1, 5, 10, 25, 100}, 15},
		{[]int{1, 4, 15, 20, 50}, 23},
		{[]int{1, 5, 10, 21, 25}, 63},
		{[]int{1, 2, 5, 10, 20, 50, 100}, 999},
		{[]int{5, 10}, 3},
		{[]int{1, 2, 5}, -5},
	} {
		call := fmt.Sprintf("Change(%v, %d)", tc.coins, tc.target)
		coins, err := Change(tc.coins, tc.target)
		fmt.Printf("%s = %v, %v\n", call, coins, err)
	}
}
