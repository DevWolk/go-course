package main

import (
	"fmt"
	"iter"
)

// Evens returns an iterator over the even numbers below limit.
//
// Bug: it ignores the result of yield, so it keeps going after the loop
// has stopped. The fix is
//
//	if !yield(i) {
//		return
//	}
func Evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < limit; i += 2 {
			yield(i)
		}
	}
}

func main() {
	// A loop that takes every value works: yield never returns false.
	for v := range Evens(6) {
		fmt.Println("all:", v)
	}

	// A loop that stops early panics: yield returns false on 2, Evens
	// calls it again with 4, and the runtime stops the program.
	for v := range Evens(10) {
		fmt.Println("first two:", v)

		if v == 2 {
			break
		}
	}

	// Reached only once Evens returns when yield returns false.
	fmt.Println("done")
}
