package main

import "fmt"

// main calls the exercise's method on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, dna := range []DNA{"", "G", "GGGGGGG", "AGCTTTTCATTCTGACTGCAACGGGCAATATGTCTCTGTGTGGATTAAAAAAAGAGTGTCTGATAGCAGC", "AGXXACT"} {
		h, err := dna.Counts()
		fmt.Printf("DNA(%q).Counts() = A:%d C:%d G:%d T:%d, %v\n", dna, h['A'], h['C'], h['G'], h['T'], err)
	}
}
