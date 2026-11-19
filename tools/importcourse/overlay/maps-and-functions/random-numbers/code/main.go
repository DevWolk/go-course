package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for range 3 {
		fmt.Println("RollADie() =", RollADie())
	}

	fmt.Println("GenerateWandEnergy() =", GenerateWandEnergy())
	fmt.Println("ShuffleAnimals() =", ShuffleAnimals())
}
