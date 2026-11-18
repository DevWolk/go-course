package main

import (
	"fmt"
	"maps"
	"slices"
)

// go generate runs the command on this line. go build, go run and go test
// never do; they compile colors_gen.go as it is.
//
//go:generate go run ./gen

// RGB is a color.
type RGB struct{ R, G, B uint8 }

func (c RGB) String() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func main() {
	for _, name := range slices.Sorted(maps.Keys(palette)) {
		c := palette[name]
		fmt.Printf("%-7s %v  rgb(%d, %d, %d)\n", name, c, c.R, c.G, c.B)
	}
}
