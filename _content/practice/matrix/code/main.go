package main

import "fmt"

// Matrix is a grid of integers.
// TODO: choose a representation.
type Matrix struct{}

// New parses a matrix from s: one row per line, numbers separated by spaces.
// It returns an error if a number is invalid or the rows differ in length.
func New(s string) (Matrix, error) {
	return Matrix{}, nil // TODO
}

// Cols and Rows must return the results without affecting the matrix.
func (m Matrix) Cols() [][]int {
	return nil // TODO
}

// Rows returns the rows of m, top to bottom.
func (m Matrix) Rows() [][]int {
	return nil // TODO
}

// Set stores val at row and col, counted from 0. It reports false if the
// position is outside the matrix.
func (m Matrix) Set(row, col, val int) bool {
	return false // TODO
}

func main() {
	m, err := New("9 8 7\n5 3 2\n6 6 7")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("rows:", m.Rows())
	fmt.Println("cols:", m.Cols())
}
