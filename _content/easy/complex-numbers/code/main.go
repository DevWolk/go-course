package main

import "fmt"

// main calls the exercise's methods on a few numbers. Run shows what your
// code returns now; Check runs the tests. Number has no constructor, so main
// builds its numbers from the zero value with Exp and Times.
func main() {
	a := Number{}.Exp()
	b := a.Times(3)
	fmt.Printf("a := Number{}.Exp() = %v\n", complex(a.Real(), a.Imaginary()))
	fmt.Printf("b := a.Times(3) = %v\n", complex(b.Real(), b.Imaginary()))

	sum := b.Add(a)
	difference := b.Subtract(a)
	product := b.Multiply(b)
	quotient := b.Divide(a.Times(2))
	conjugate := b.Conjugate()
	fmt.Printf("b.Add(a) = %v\n", complex(sum.Real(), sum.Imaginary()))
	fmt.Printf("b.Subtract(a) = %v\n", complex(difference.Real(), difference.Imaginary()))
	fmt.Printf("b.Multiply(b) = %v\n", complex(product.Real(), product.Imaginary()))
	fmt.Printf("b.Divide(a.Times(2)) = %v\n", complex(quotient.Real(), quotient.Imaginary()))
	fmt.Printf("b.Conjugate() = %v\n", complex(conjugate.Real(), conjugate.Imaginary()))
	fmt.Printf("b.Abs() = %v\n", b.Abs())
}
