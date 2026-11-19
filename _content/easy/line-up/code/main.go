package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, in := range []struct {
		name   string
		number int
	}{
		{"Mary", 1},
		{"Haruto", 2},
		{"Henriette", 3},
		{"Gianna", 4},
		{"Jacqueline", 11},
		{"Ingrid", 22},
		{"Knud", 112},
	} {
		fmt.Printf("Format(%q, %d) = %q\n", in.name, in.number, Format(in.name, in.number))
	}
}
