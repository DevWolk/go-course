package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, input := range []string{"(223) 456-7890", "+1 (223) 456-7890", "123456789", "523-abc-7890", "(223) 056-7890"} {
		number, err := Number(input)
		fmt.Printf("Number(%q) = %q, %v\n", input, number, err)
	}
	areaCode, err := AreaCode("(223) 456-7890")
	fmt.Printf("AreaCode(%q) = %q, %v\n", "(223) 456-7890", areaCode, err)
	formatted, err := Format("223.456.7890")
	fmt.Printf("Format(%q) = %q, %v\n", "223.456.7890", formatted, err)
}
