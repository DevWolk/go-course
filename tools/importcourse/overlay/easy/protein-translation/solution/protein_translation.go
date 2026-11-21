package main

import "errors"

// ErrStop indicates that one of the stop codons was read.
var ErrStop = errors.New("stop")

// ErrInvalidBase indicates that an unrecognized codon was read.
var ErrInvalidBase = errors.New("invalid base")

// FromCodon returns the protein for the given codon.
// If the codon is a stop codon, it returns ErrStop.
// If the codon is unrecognized, it returns ErrInvalidBase.
func FromCodon(codon string) (string, error) {
	switch codon {
	case "UAA", "UAG", "UGA":
		return "", ErrStop
	case "AUG":
		return "Methionine", nil
	case "UUU", "UUC":
		return "Phenylalanine", nil
	case "UUA", "UUG":
		return "Leucine", nil
	case "UCU", "UCC", "UCA", "UCG":
		return "Serine", nil
	case "UAU", "UAC":
		return "Tyrosine", nil
	case "UGU", "UGC":
		return "Cysteine", nil
	case "UGG":
		return "Tryptophan", nil
	default:
		return "", ErrInvalidBase
	}
}

// FromRNA returns the proteins of an RNA strand up to the first stop codon.
// It returns ErrInvalidBase for an unknown codon or an incomplete one.
func FromRNA(rna string) ([]string, error) {
	var proteins []string
	for i := 0; i < len(rna); i += 3 {
		if i+3 > len(rna) {
			return nil, ErrInvalidBase
		}
		protein, err := FromCodon(rna[i : i+3])
		if errors.Is(err, ErrStop) {
			break
		}
		if err != nil {
			return nil, err
		}
		proteins = append(proteins, protein)
	}
	return proteins, nil
}
