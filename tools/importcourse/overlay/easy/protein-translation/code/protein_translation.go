package main

import "errors"

// ErrStop indicates that one of the stop codons was read.
var ErrStop = errors.New("stop")

// ErrInvalidBase indicates that an unrecognized codon was read.
var ErrInvalidBase = errors.New("invalid base")

func FromRNA(rna string) ([]string, error) {
	return nil, nil // TODO: implement
}

func FromCodon(codon string) (string, error) {
	return "", nil // TODO: implement
}
