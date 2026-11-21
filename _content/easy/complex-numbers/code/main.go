package main

import "fmt"

// main calls the exercise's methods on two numbers. Run shows what your
// code returns now; Check runs the tests.
func main() {
	a := Number{1, 2}
	b := Number{3, 4}
	fmt.Printf("a = %s, b = %s\n", show(a), show(b))
	fmt.Printf("a.Add(b) = %s\n", show(a.Add(b)))
	fmt.Printf("a.Subtract(b) = %s\n", show(a.Subtract(b)))
	fmt.Printf("a.Multiply(b) = %s\n", show(a.Multiply(b)))
	fmt.Printf("a.Divide(b) = %s\n", show(a.Divide(b)))
	fmt.Printf("a.Times(2) = %s\n", show(a.Times(2)))
	fmt.Printf("a.Conjugate() = %s\n", show(a.Conjugate()))
	fmt.Printf("b.Abs() = %g\n", b.Abs())
	fmt.Printf("Number{0, 0}.Exp() = %s\n", show(Number{0, 0}.Exp()))
}

// show formats n as a + bi.
func show(n Number) string {
	return fmt.Sprintf("%g%+gi", n.Real(), n.Imaginary())
}
