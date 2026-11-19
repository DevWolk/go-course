package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, nested := range []any{
		[]any{0, 1, 2},
		[]any{1, []any{2, 3, 4, 5, 6, 7}, 8},
		[]any{0, 2, []any{[]any{2, 3}, 8, 100, 4, []any{[]any{[]any{50}}}}, -2},
		[]any{1, nil, nil, 4},
	} {
		fmt.Printf("Flatten(%v) = %v\n", nested, Flatten(nested))
	}
}
