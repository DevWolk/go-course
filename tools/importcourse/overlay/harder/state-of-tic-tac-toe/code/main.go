package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, board := range [][]string{
		{"XOO", "X  ", "X  "},
		{"XOX", "OXO", "XOX"},
		{"XOX", "XXO", "OXO"},
		{"X  ", " XO", "OX "},
		{"XX ", "   ", "   "},
		{"XXX", "OOO", "   "},
	} {
		state, err := StateOfTicTacToe(board)
		fmt.Printf("StateOfTicTacToe(%q) = %q, %v\n", board, state, err)
	}
}
