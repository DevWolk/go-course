package main

import (
	"fmt"
	"strings"
)

// main counts the rectangles in a few diagrams from the tests.
func main() {
	for _, diagram := range [][]string{
		{
			"+-+",
			"| |",
			"+-+",
		},
		{
			"  +-+",
			"  | |",
			"+-+-+",
			"| | |",
			"+-+-+",
		},
		{
			"++",
			"++",
		},
		{
			"+------+----+",
			"|      |    |",
			"+------+    |",
			"|   |       |",
			"+---+-------+",
		},
	} {
		fmt.Println(strings.Join(diagram, "\n"))
		fmt.Printf("Count(diagram) = %d\n\n", Count(diagram))
	}
}
