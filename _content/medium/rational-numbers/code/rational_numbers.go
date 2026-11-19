package main

type Rational struct {
	numerator, denominator int
}

// Reduce simplifies a Rational, eg changing Rational{4, 2} into Rational{2, 1}.
func (r Rational) Reduce() Rational {
	return Rational{} // TODO: implement
}

func (r Rational) Add(s Rational) Rational {
	return Rational{} // TODO: implement
}

func (r Rational) Sub(s Rational) Rational {
	return Rational{} // TODO: implement
}

func (r Rational) Mul(s Rational) Rational {
	return Rational{} // TODO: implement
}

func (r Rational) Div(s Rational) Rational {
	return Rational{} // TODO: implement
}

func (r Rational) Abs() Rational {
	return Rational{} // TODO: implement
}

// Compute r ^ power, a rational raised to an int exponent.
func (r Rational) Exprational(power int) Rational {
	return Rational{} // TODO: implement
}

// Compute base ^ r, an int raised to a rational.
func (r Rational) Expreal(base int) float64 {
	return 0 // TODO: implement
}
