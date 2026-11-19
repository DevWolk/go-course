package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	layers := []string{"sauce", "noodles", "sauce", "meat", "mozzarella", "noodles"}
	fmt.Printf("layers = %q\n", layers)
	fmt.Printf("PreparationTime(layers, 3) = %d\n", PreparationTime(layers, 3))
	fmt.Printf("PreparationTime(layers, 0) = %d\n", PreparationTime(layers, 0))

	noodles, sauce := Quantities(layers)
	fmt.Printf("Quantities(layers) = %d, %v\n", noodles, sauce)

	friendsList := []string{"noodles", "sauce", "mozzarella", "kampot pepper"}
	myList := []string{"noodles", "meat", "sauce", "mozzarella", "?"}
	AddSecretIngredient(friendsList, myList)
	fmt.Printf("after AddSecretIngredient(friendsList, myList), myList = %q\n", myList)

	amounts := []float64{1.2, 3.6, 10.5}
	fmt.Printf("ScaleRecipe(%v, 4) = %v\n", amounts, ScaleRecipe(amounts, 4))
}
