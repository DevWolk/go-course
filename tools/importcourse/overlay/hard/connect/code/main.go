package main

import (
	"fmt"
	"strings"
)

// main finds the winner of a few boards from the tests. The tests remove the
// spaces before they call ResultOf, and so does this program.
func main() {
	for _, board := range [][]string{
		{
			". . . . .",
			" . . . . .",
			"  . . . . .",
			"   . . . . .",
			"    . . . . .",
		},
		{
			"X",
		},
		{
			". O . .",
			" O X X X",
			"  O X O .",
			"   X X O X",
			"    . O X .",
		},
		{
			". O . .",
			" O X X X",
			"  O O O .",
			"   X X O X",
			"    . O X .",
		},
		{
			"X O . .",
			" O X X X",
			"  O X O .",
			"   . O X .",
			"    X X O O",
		},
	} {
		lines := make([]string, len(board))
		for i, line := range board {
			lines[i] = strings.ReplaceAll(line, " ", "")
		}
		winner, err := ResultOf(lines)
		fmt.Printf("ResultOf(%q) = %q, %v\n", lines, winner, err)
	}
}
