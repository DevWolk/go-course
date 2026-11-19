package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, codon := range []string{"AUG", "UGG", "UAA", "ABC"} {
		protein, err := FromCodon(codon)
		fmt.Printf("FromCodon(%q) = %q, %v\n", codon, protein, err)
	}
	for _, rna := range []string{"AUGUUUUGG", "UGGUAGUGG", "XYZ"} {
		proteins, err := FromRNA(rna)
		fmt.Printf("FromRNA(%q) = %q, %v\n", rna, proteins, err)
	}
}
