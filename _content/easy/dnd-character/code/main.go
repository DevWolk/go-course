package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, score := range []int{3, 10, 11, 18} {
		fmt.Printf("Modifier(%d) = %d\n", score, Modifier(score))
	}
	fmt.Printf("Ability() = %d\n", Ability())
	fmt.Printf("GenerateCharacter() = %+v\n", GenerateCharacter())
}
