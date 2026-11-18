package main

import (
	"errors"
	"fmt"
)

// Distance returns the number of positions at which the strands a and b
// differ. It returns an error if a and b have different lengths.
func Distance(a, b string) (d int, err error) {
	if len(b) != len(a) {
		return 0, errors.New("strings of unequal length")
	}
	for i := range len(a) {
		if a[i] != b[i] {
			d++
		}
	}
	return d, err
}

func main() {
	fmt.Println(Distance("GAGCCTACTAACGGGAT", "CATCGTAATGACGGCCT"))
	fmt.Println(Distance("AATG", "AAA"))
}
