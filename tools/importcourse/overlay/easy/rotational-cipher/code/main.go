package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, in := range []struct {
		plain string
		shift int
	}{
		{"a", 1},
		{"n", 13},
		{"OMG", 5},
		{"Testing 1 2 3 testing", 4},
		{"Let's eat, Grandma!", 21},
		{"The quick brown fox jumps over the lazy dog.", 13},
	} {
		fmt.Printf("RotationalCipher(%q, %d) = %q\n", in.plain, in.shift, RotationalCipher(in.plain, in.shift))
	}
}
