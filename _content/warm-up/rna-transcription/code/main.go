package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, dna := range []string{"C", "G", "T", "A", "ACGTGGTCTTAA"} {
		fmt.Printf("ToRNA(%q) = %q\n", dna, ToRNA(dna))
	}
}
