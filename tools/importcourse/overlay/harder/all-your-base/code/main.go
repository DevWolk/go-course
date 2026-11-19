package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	inputs := []struct {
		inputBase   int
		inputDigits []int
		outputBase  int
	}{
		{2, []int{1, 0, 1, 0, 1, 0}, 10},
		{10, []int{4, 2}, 2},
		{3, []int{1, 1, 2, 0}, 16},
		{97, []int{3, 46, 60}, 73},
		{10, []int{0, 0, 0}, 2},
		{1, []int{0}, 10},
		{2, []int{1, 2, 1, 0, 1, 0}, 10},
	}
	for _, in := range inputs {
		digits, err := ConvertToBase(in.inputBase, in.inputDigits, in.outputBase)
		fmt.Printf("ConvertToBase(%d, %v, %d) = %v, %v\n", in.inputBase, in.inputDigits, in.outputBase, digits, err)
	}
}
