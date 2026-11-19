package main

import "fmt"

// main builds a small reactor like the tests do and prints the values and
// the callbacks it sees.
func main() {
	r := New()
	if r == nil {
		fmt.Println("New() = nil")
		return
	}
	input := r.CreateInput(1)
	if input == nil {
		fmt.Println("r.CreateInput(1) = nil")
		return
	}
	fmt.Println("input.Value() =", input.Value())

	plusOne := r.CreateCompute1(input, func(x int) int { return x + 1 })
	timesTen := r.CreateCompute1(input, func(x int) int { return x * 10 })
	if plusOne == nil || timesTen == nil {
		fmt.Println("r.CreateCompute1 returned nil")
		return
	}
	sum := r.CreateCompute2(plusOne, timesTen, func(a, b int) int { return a + b })
	if sum == nil {
		fmt.Println("r.CreateCompute2 returned nil")
		return
	}
	fmt.Println("plusOne.Value() =", plusOne.Value())
	fmt.Println("sum.Value() =", sum.Value())

	canceler := sum.AddCallback(func(v int) { fmt.Println("  callback: sum changed to", v) })
	fmt.Println("input.SetValue(3)")
	input.SetValue(3)
	fmt.Println("sum.Value() =", sum.Value())
	fmt.Println("input.SetValue(3) again")
	input.SetValue(3)
	if canceler == nil {
		fmt.Println("sum.AddCallback returned nil")
		return
	}
	canceler.Cancel()
	fmt.Println("canceler.Cancel(); input.SetValue(4)")
	input.SetValue(4)
	fmt.Println("sum.Value() =", sum.Value())
}
