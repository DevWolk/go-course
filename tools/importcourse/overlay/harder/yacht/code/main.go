package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, roll := range []struct {
		dice     []int
		category string
	}{
		{[]int{5, 5, 5, 5, 5}, "yacht"},
		{[]int{3, 1, 1, 5, 1}, "ones"},
		{[]int{2, 2, 4, 4, 4}, "full house"},
		{[]int{2, 2, 4, 4, 5}, "full house"},
		{[]int{3, 5, 4, 1, 2}, "little straight"},
		{[]int{4, 6, 2, 5, 3}, "big straight"},
		{[]int{6, 6, 4, 6, 6}, "four of a kind"},
		{[]int{3, 3, 5, 6, 6}, "choice"},
	} {
		// Format the call first: Score may sort the dice in place.
		call := fmt.Sprintf("Score(%v, %q)", roll.dice, roll.category)
		fmt.Printf("%s = %d\n", call, Score(roll.dice, roll.category))
	}
}
