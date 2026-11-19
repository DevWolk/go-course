package main

import "fmt"

// main solves a few small puzzles from the tests.
func main() {
	for _, puzzle := range []string{
		"I + BB == ILL",
		"A == B",
		"ACA + DD == BD",
		"AS + A == MOM",
		"NO + NO + TOO == LATE",
	} {
		solution, err := Solve(puzzle)
		fmt.Printf("Solve(%q) = %v, %v\n", puzzle, solution, err)
	}
}
