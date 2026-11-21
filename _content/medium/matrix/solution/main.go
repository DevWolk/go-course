package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Matrix is a grid of integers.
type Matrix [][]int

// New parses a matrix from s: one row per line, numbers separated by spaces.
// It returns an error if a number is invalid or the rows differ in length.
func New(s string) (Matrix, error) {
	var err error
	lines := strings.Split(s, "\n")
	m := make(Matrix, len(lines))
	for i, l := range lines {
		ws := strings.Fields(l)
		if i > 0 && len(ws) != len(m[0]) {
			return nil, errors.New("rows have unequal length")
		}
		row := make([]int, len(ws))
		for i, w := range ws {
			if row[i], err = strconv.Atoi(w); err != nil {
				return nil, errors.New("invalid int in element data")
			}
		}
		m[i] = row
	}
	return m, nil
}

// Set stores val at row and col, counted from 0. It reports false if the
// position is outside the matrix.
func (m Matrix) Set(row, col, val int) (ok bool) {
	if row < 0 || row >= len(m) || col < 0 {
		return false
	}
	if cols := len(m[0]); col >= cols {
		return false
	}
	m[row][col] = val
	return true
}

// Rows returns the rows of m, top to bottom.
func (m Matrix) Rows() [][]int {
	r := make([][]int, len(m))
	for i, mr := range m {
		r[i] = slices.Clone(mr)
	}
	return r
}

// Cols and Rows must return the results without affecting the matrix.
func (m Matrix) Cols() [][]int {
	if len(m) == 0 {
		return nil
	}
	c := make([][]int, len(m[0]))
	for i := range c {
		col := make([]int, len(m))
		for j := range col {
			col[j] = m[j][i]
		}
		c[i] = col
	}
	return c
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
