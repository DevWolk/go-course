package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	fmt.Printf("AllergicTo(3, %q) = %t\n", "eggs", AllergicTo(3, "eggs"))
	fmt.Printf("AllergicTo(3, %q) = %t\n", "shellfish", AllergicTo(3, "shellfish"))
	fmt.Printf("AllergicTo(255, %q) = %t\n", "cats", AllergicTo(255, "cats"))
	fmt.Printf("Allergies(5) = %q\n", Allergies(5))
	fmt.Printf("Allergies(248) = %q\n", Allergies(248))
	fmt.Printf("Allergies(257) = %q\n", Allergies(257))
}
