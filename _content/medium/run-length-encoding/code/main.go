package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, s := range []string{"XYZ", "AABBBCCCC", "  hsqq qww  "} {
		fmt.Printf("RunLengthEncode(%q) = %q\n", s, RunLengthEncode(s))
	}

	for _, s := range []string{"2A3B4C", "12WB12W3B24WB"} {
		fmt.Printf("RunLengthDecode(%q) = %q\n", s, RunLengthDecode(s))
	}

	s := "zzz ZZ  zZ"
	fmt.Printf("RunLengthDecode(RunLengthEncode(%q)) = %q\n", s, RunLengthDecode(RunLengthEncode(s)))
}
