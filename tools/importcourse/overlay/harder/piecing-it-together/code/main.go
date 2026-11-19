package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, details := range []PuzzleDetails{
		{Pieces: 1000, AspectRatio: 1.6},
		{Rows: 32, Format: "square"},
		{Inside: 324, AspectRatio: 1},
		{Pieces: 300, Border: 70, Format: "portrait"},
		{Pieces: 1500, Format: "landscape"},
		{Rows: 100, Columns: 1000, Format: "square"},
	} {
		result, err := JigsawData(details)
		fmt.Printf("JigsawData(%+v) =\n  %+v, %v\n", details, result, err)
	}
}
