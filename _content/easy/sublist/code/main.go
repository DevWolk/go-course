package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, in := range []struct{ l1, l2 []int }{
		{[]int{}, []int{1, 2, 3}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{1, 2, 3}, []int{2, 3, 4}},
		{[]int{2, 3, 4}, []int{0, 1, 2, 3, 4, 5}},
		{[]int{0, 1, 2, 3, 4, 5}, []int{2, 3}},
	} {
		fmt.Printf("Sublist(%v, %v) = %q\n", in.l1, in.l2, Sublist(in.l1, in.l2))
	}
}
