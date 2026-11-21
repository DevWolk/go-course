package main

// DNA is a strand of nucleotides.
type DNA string

// Histogram maps each nucleotide to its count in a strand.
type Histogram map[byte]int

// Counts generates a histogram of valid nucleotides in the given DNA.
// Returns an error if d contains an invalid nucleotide.
//
// Counts is a method on the DNA type. A method is a function with a special receiver argument.
// The receiver appears in its own argument list between the func keyword and the method name.
// Here, the Counts method has a receiver of type DNA named d.
func (d DNA) Counts() (Histogram, error) {
	return nil, nil // TODO: implement
}
