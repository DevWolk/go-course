package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, input := range []string{
		"\n _ \n| |\n|_|\n   ",
		"\n    _  _     _  _  _  _  _  _ \n  | _| _||_||_ |_   ||_||_|| |\n  ||_  _|  | _||_|  ||_| _||_|\n                              ",
		"\n       _     _           _ \n  |  || |  || |     || || |\n  |  | _|  ||_|  |  ||_||_|\n                           ",
		"\n    _  _ \n  | _| _|\n  ||_  _|\n         \n    _  _ \n|_||_ |_ \n  | _||_|\n         \n _  _  _ \n  ||_||_|\n  ||_| _|\n         ",
		"\n _ \n| |\n   ",
	} {
		digits, err := Recognize(input)
		fmt.Printf("Recognize(%s) = %q, %v\n\n", input, digits, err)
	}
}
