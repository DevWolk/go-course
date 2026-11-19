package main

// DescribeNumber should return a string describing the number.
func DescribeNumber(f float64) string {
	return "" // TODO: implement
}

type NumberBox interface {
	Number() int
}

// DescribeNumberBox should return a string describing the NumberBox.
func DescribeNumberBox(nb NumberBox) string {
	return "" // TODO: implement
}

type FancyNumber struct {
	n string
}

func (i FancyNumber) Value() string {
	return i.n
}

type FancyNumberBox interface {
	Value() string
}

// ExtractFancyNumber should return the integer value for a FancyNumber
// and 0 if any other FancyNumberBox is supplied.
func ExtractFancyNumber(fnb FancyNumberBox) int {
	return 0 // TODO: implement
}

// DescribeFancyNumberBox should return a string describing the FancyNumberBox.
func DescribeFancyNumberBox(fnb FancyNumberBox) string {
	return "" // TODO: implement
}

// DescribeAnything should return a string describing whatever it contains.
func DescribeAnything(i any) string {
	return "" // TODO: implement
}
