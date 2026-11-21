package main

import "slices"

var allergens = []string{"eggs", "peanuts", "shellfish", "strawberries", "tomatoes", "chocolate", "pollen", "cats"}

func Allergies(i uint) []string {
	var result []string
	for _, v := range allergens {
		if AllergicTo(i, v) {
			result = append(result, v)
		}
	}
	return result
}

func AllergicTo(i uint, allergen string) bool {
	index := slices.Index(allergens, allergen)
	return index >= 0 && i&(1<<index) != 0
}
