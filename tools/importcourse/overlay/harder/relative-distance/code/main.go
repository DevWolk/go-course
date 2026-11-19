package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, tc := range []struct {
		tree             map[string][]string
		personA, personB string
	}{
		{map[string][]string{"Tomoko": {"Aditi"}, "Vera": {"Tomoko"}}, "Vera", "Tomoko"},
		{map[string][]string{"Dalia": {"Olga", "Yassin"}}, "Olga", "Yassin"},
		{map[string][]string{"Khadija": {"Mateo"}, "Mateo": {"Rami"}}, "Khadija", "Rami"},
		{map[string][]string{"Kaito": {"Elif"}, "Priya": {"Rami"}}, "Priya", "Kaito"},
	} {
		degree, ok := DegreeOfSeparation(tc.tree, tc.personA, tc.personB)
		fmt.Printf("DegreeOfSeparation(%v, %q, %q) = %d, %t\n", tc.tree, tc.personA, tc.personB, degree, ok)
	}
}
