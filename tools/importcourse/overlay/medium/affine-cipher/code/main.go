package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	encoded, err := Encode("yes", 5, 7)
	fmt.Printf("Encode(%q, 5, 7) = %q, %v\n", "yes", encoded, err)

	encoded, err = Encode("Testing,1 2 3, testing.", 3, 4)
	fmt.Printf("Encode(%q, 3, 4) = %q, %v\n", "Testing,1 2 3, testing.", encoded, err)

	encoded, err = Encode("This is a test.", 6, 17)
	fmt.Printf("Encode(%q, 6, 17) = %q, %v\n", "This is a test.", encoded, err)

	decoded, err := Decode("tytgn fjr", 3, 7)
	fmt.Printf("Decode(%q, 3, 7) = %q, %v\n", "tytgn fjr", decoded, err)

	decoded, err = Decode("vszzm    cly   yd cg    qdp", 15, 16)
	fmt.Printf("Decode(%q, 15, 16) = %q, %v\n", "vszzm    cly   yd cg    qdp", decoded, err)

	decoded, err = Decode("Test", 13, 5)
	fmt.Printf("Decode(%q, 13, 5) = %q, %v\n", "Test", decoded, err)
}
