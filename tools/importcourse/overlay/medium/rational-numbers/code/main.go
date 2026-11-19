package main

import "fmt"

// main calls the exercise's methods on a few inputs from its tests.
func main() {
	a, b := Rational{1, 2}, Rational{2, 3}
	fmt.Printf("%v.Add(%v) = %v\n", a, b, a.Add(b))
	fmt.Printf("%v.Sub(%v) = %v\n", a, b, a.Sub(b))
	fmt.Printf("%v.Mul(%v) = %v\n", a, b, a.Mul(b))
	fmt.Printf("%v.Div(%v) = %v\n", a, b, a.Div(b))

	neg := Rational{-4, 6}
	fmt.Printf("%v.Abs() = %v\n", neg, neg.Abs())
	fmt.Printf("%v.Reduce() = %v\n", neg, neg.Reduce())

	r := Rational{3, 5}
	fmt.Printf("%v.Exprational(-2) = %v\n", r, r.Exprational(-2))

	e := Rational{4, 3}
	fmt.Printf("%v.Expreal(8) = %g\n", e, e.Expreal(8))
}
