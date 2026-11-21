package main

// PreparationTime estimates the preparation time based on the number of layers and an average time per layer and returns it.
func PreparationTime(layers []string, avgPrepTime int) int {
	if avgPrepTime == 0 {
		avgPrepTime = 2
	}
	return len(layers) * avgPrepTime
}

// Quantities calculates and returns how many noodles and much sauce are needed for the given layers.
func Quantities(layers []string) (noodles int, sauce float64) {
	for _, layer := range layers {
		switch layer {
		case "noodles":
			noodles += 50
		case "sauce":
			sauce += 0.2
		}
	}
	return noodles, sauce
}

// AddSecretIngredient replaces the secret ingredient of your list with the last ingredient from your friend's list.
func AddSecretIngredient(friendsList, myList []string) {
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}

// ScaleRecipe makes a new slice of float64s from an input slice scaled by a number of portions.
func ScaleRecipe(list []float64, portions int) []float64 {
	output := make([]float64, len(list))
	for i, quantity := range list {
		output[i] = quantity * float64(portions) / 2
	}
	return output
}
