package main

// Kind is what KindFromSides returns. You may change its type, as long as
// the tests can still use the four constants below.
type Kind string

const (
	NaT Kind = "not a triangle"
	Equ Kind = "equilateral"
	Iso Kind = "isosceles"
	Sca Kind = "scalene"
)

// KindFromSides reports which kind of triangle the sides a, b and c make.
func KindFromSides(a, b, c float64) Kind {
	return NaT // TODO: implement
}
