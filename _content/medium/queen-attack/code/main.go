package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	positions := [][2]string{
		{"e3", "g7"},
		{"e3", "g3"},
		{"f5", "f3"},
		{"c3", "e1"},
		{"b4", "b4"},
		{"a8", "b9"},
	}
	for _, p := range positions {
		ok, err := CanQueenAttack(p[0], p[1])
		fmt.Printf("CanQueenAttack(%q, %q) = %t, %v\n", p[0], p[1], ok, err)
	}
}
