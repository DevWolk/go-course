package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, in := range []struct {
		digits string
		span   int
	}{
		{"29", 2},
		{"576802143", 2},
		{"1027839564", 3},
		{"99099", 3},
		{"123", 4},
		{"1234a5", 2},
		{"12345", -1},
	} {
		product, err := LargestSeriesProduct(in.digits, in.span)
		fmt.Printf("LargestSeriesProduct(%q, %d) = %d, %v\n", in.digits, in.span, product, err)
	}
}
