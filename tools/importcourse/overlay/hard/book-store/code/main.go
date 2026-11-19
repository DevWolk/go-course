package main

import "fmt"

// main prices a few baskets from the tests.
func main() {
	for _, basket := range [][]int{
		{1},
		{2, 2},
		{1, 2, 3},
		{1, 2, 3, 4, 5},
		{1, 1, 2, 2, 3, 3, 4, 5},
		{},
	} {
		call := fmt.Sprintf("Cost(%v)", basket)
		fmt.Printf("%s = %d\n", call, Cost(basket))
	}
}
