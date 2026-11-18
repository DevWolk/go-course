package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Tally reads match results from reader, one per line, and writes the
// league table to writer. It returns an error for a line it cannot parse.
func Tally(reader io.Reader, writer io.Writer) error {
	return nil // TODO
}

const results = `Allegoric Alaskans;Blithering Badgers;win
Devastating Donkeys;Courageous Californians;draw
Devastating Donkeys;Allegoric Alaskans;win
Courageous Californians;Blithering Badgers;loss
Blithering Badgers;Devastating Donkeys;loss
Allegoric Alaskans;Courageous Californians;win
`

func main() {
	if err := Tally(strings.NewReader(results), os.Stdout); err != nil {
		fmt.Println(err)
	}
}
