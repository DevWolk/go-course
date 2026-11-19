package main

import "fmt"

// main evaluates a few programs from the tests.
func main() {
	for _, input := range [][]string{
		{"1 2 3 4 5"},
		{"1 2 + 4 -"},
		{"1 2 swap"},
		{"1 2 over"},
		{": dup-twice dup dup ;", "1 dup-twice"},
		{": foo 5 ;", ": bar foo ;", ": foo 6 ;", "bar foo"},
		{"4 0 /"},
		{"1 +"},
		{"foo"},
	} {
		stack, err := Forth(input)
		fmt.Printf("Forth(%q) = %v, %v\n", input, stack, err)
	}
}
