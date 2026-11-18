package main

import "fmt"

// Distance returns the number of positions at which the strands a and b
// differ. It returns an error if a and b have different lengths.
func Distance(a, b string) (int, error) {
	return 0, nil // TODO: count the differences; return an error for unequal lengths
}

func main() {
	fmt.Println(Distance("GAGCCTACTAACGGGAT", "CATCGTAATGACGGCCT"))
	fmt.Println(Distance("AATG", "AAA"))
}
