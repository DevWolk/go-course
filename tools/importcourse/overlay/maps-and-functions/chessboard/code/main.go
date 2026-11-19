package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	board := Chessboard{
		"A": File{true, false, true, false, false, false, false, true},
		"B": File{false, false, false, false, true, false, false, false},
		"C": File{false, false, true, false, false, false, false, false},
		"D": File{false, false, false, false, false, false, false, false},
		"E": File{false, false, false, false, false, true, false, true},
		"F": File{false, false, false, false, false, false, false, false},
		"G": File{false, false, false, true, false, false, false, false},
		"H": File{true, true, true, true, true, true, false, true},
	}

	fmt.Printf("CountInFile(board, %q) = %d\n", "A", CountInFile(board, "A"))
	fmt.Printf("CountInFile(board, %q) = %d\n", "D", CountInFile(board, "D"))
	fmt.Printf("CountInRank(board, 1) = %d\n", CountInRank(board, 1))
	fmt.Printf("CountInRank(board, 8) = %d\n", CountInRank(board, 8))
	fmt.Printf("CountAll(board) = %d\n", CountAll(board))
	fmt.Printf("CountOccupied(board) = %d\n", CountOccupied(board))
}
