package main

import (
	"fmt"
	"iter"
)

// Countdown returns an iterator over n, n-1, ..., 1.
// The prints show when the loop body runs and when the iterator ends.
func Countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer fmt.Println("  countdown: returned")

		for i := n; i > 0; i-- {
			if !yield(i) {
				fmt.Println("  countdown: yield returned false")
				return
			}
		}
	}
}

// Numbered returns an iterator over the line number and text of each line,
// counting from 1.
func Numbered(lines []string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, line := range lines {
			if !yield(i+1, line) {
				return
			}
		}
	}
}

func main() {
	// Range over an integer: i takes the values 0, 1 and 2.
	for i := range 3 {
		fmt.Print(i, " ")
	}

	fmt.Println()

	// Leave out the variable when only the count matters.
	for range 2 {
		fmt.Println("tick")
	}

	fmt.Println("whole sequence:")

	for v := range Countdown(3) {
		fmt.Println(v)
	}

	fmt.Println("break after 4:")

	for v := range Countdown(5) {
		fmt.Println(v)

		if v == 4 {
			break
		}
	}

	fmt.Println("after the loop")

	// An iterator is an ordinary function. Called by hand, the function
	// literal plays the part of the loop body.
	fmt.Println("called by hand:")
	Countdown(3)(func(v int) bool {
		fmt.Println(v)
		return v != 2 // false asks the iterator to stop
	})

	// A Seq2 gives two loop variables, like ranging over a slice or a map.
	for n, line := range Numbered([]string{"package main", "", "func main() {}"}) {
		fmt.Printf("%d: %q\n", n, line)
	}
}
