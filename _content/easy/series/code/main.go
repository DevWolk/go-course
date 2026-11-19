package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, in := range []struct {
		n int
		s string
	}{
		{1, "12"},
		{2, "9142"},
		{3, "777777"},
		{6, "12345"},
	} {
		fmt.Printf("All(%d, %q) = %q\n", in.n, in.s, All(in.n, in.s))
	}
	fmt.Printf("UnsafeFirst(%d, %q) = %q\n", 2, "9142", UnsafeFirst(2, "9142"))
	fmt.Printf("UnsafeFirst(%d, %q) = %q\n", 5, "918493904243", UnsafeFirst(5, "918493904243"))
}
