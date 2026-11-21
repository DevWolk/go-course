package main

import (
	"errors"
	"strings"
)

var digits = map[string]byte{
	" _ | ||_|   ": '0',
	"     |  |   ": '1',
	" _  _||_    ": '2',
	" _  _| _|   ": '3',
	"   |_|  |   ": '4',
	" _ |_  _|   ": '5',
	" _ |_ |_|   ": '6',
	" _   |  |   ": '7',
	" _ |_||_|   ": '8',
	" _ |_| _|   ": '9',
}

// recognizeDigit returns the digit drawn in the cell that starts at column
// start of the four lines, or '?'.
func recognizeDigit(lines []string, start int) byte {
	var cell strings.Builder
	for _, line := range lines[:4] {
		if len(line) < start+3 {
			return '?'
		}
		cell.WriteString(line[start : start+3])
	}
	if d, ok := digits[cell.String()]; ok {
		return d
	}
	return '?'
}

// Recognize returns the digits of each row of cells, one string per row.
func Recognize(s string) ([]string, error) {
	lines := strings.Split(strings.TrimPrefix(s, "\n"), "\n")
	if len(lines)%4 != 0 {
		return nil, errors.New("number of input lines is not a multiple of four")
	}
	for _, line := range lines {
		if len(line)%3 != 0 {
			return nil, errors.New("number of input columns is not a multiple of three")
		}
	}
	var rows []string
	for ; len(lines) > 0; lines = lines[4:] {
		row := make([]byte, len(lines[0])/3)
		for i := range row {
			row[i] = recognizeDigit(lines, i*3)
		}
		rows = append(rows, string(row))
	}
	return rows, nil
}
