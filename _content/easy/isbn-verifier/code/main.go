package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, isbn := range []string{"3-598-21508-8", "3-598-21508-9", "3-598-21507-X", "3598215088", "3-598-P1581-X", "3-598-2X507-9"} {
		fmt.Printf("IsValidISBN(%q) = %t\n", isbn, IsValidISBN(isbn))
	}
}
