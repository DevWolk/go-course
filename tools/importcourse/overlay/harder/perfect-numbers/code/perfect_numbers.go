package main

import "errors"

// Classification is the category of a positive number.
type Classification string

// The classifications Classify returns.
const (
	ClassificationDeficient Classification = "deficient"
	ClassificationPerfect   Classification = "perfect"
	ClassificationAbundant  Classification = "abundant"
)

// ErrOnlyPositive is returned for a number that is not positive.
var ErrOnlyPositive = errors.New("positive number is required")

func Classify(n int64) (Classification, error) {
	return "", nil // TODO: implement
}
