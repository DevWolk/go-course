package main

// Number is a + b*i. The tests build numbers as Number{a, b}.
type Number struct {
	a, b float64
}

func (n Number) Real() float64 {
	return 0 // TODO: implement
}

func (n Number) Imaginary() float64 {
	return 0 // TODO: implement
}

func (n1 Number) Add(n2 Number) Number {
	return Number{} // TODO: implement
}

func (n1 Number) Subtract(n2 Number) Number {
	return Number{} // TODO: implement
}

func (n1 Number) Multiply(n2 Number) Number {
	return Number{} // TODO: implement
}

func (n Number) Times(factor float64) Number {
	return Number{} // TODO: implement
}

func (n1 Number) Divide(n2 Number) Number {
	return Number{} // TODO: implement
}

func (n Number) Conjugate() Number {
	return Number{} // TODO: implement
}

func (n Number) Abs() float64 {
	return 0 // TODO: implement
}

func (n Number) Exp() Number {
	return Number{} // TODO: implement
}
