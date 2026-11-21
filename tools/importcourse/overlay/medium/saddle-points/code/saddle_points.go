package main

// Matrix is a grid of tree heights, one slice per row.
type Matrix [][]int

// Pair is a position in the grid: a row and a column, both counted from 1.
type Pair struct {
	row, column int
}

func New(s string) (*Matrix, error) {
	return nil, nil // TODO: implement
}

func (m *Matrix) Saddle() []Pair {
	return nil // TODO: implement
}
