package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, code := range []uint{1, 3, 19, 15, 31, 0} {
		fmt.Printf("Handshake(%d) = %q\n", code, Handshake(code))
	}
}
