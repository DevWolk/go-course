package main

import (
	"fmt"
	"math"
)

type ErrNegativeSqrt float64

func (e ErrNegativeSqrt) Error() string {
	return fmt.Sprintf("cannot Sqrt negative number: %v", float64(e))
}

// delta is the change in z, relative to z, below which Sqrt stops. A relative
// limit works for small and for large x.
const delta = 1e-12

func Sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, ErrNegativeSqrt(x)
	}
	if x == 0 {
		return 0, nil
	}
	z, prev := 1.0, 0.0
	for math.Abs(z-prev) > delta*z {
		prev = z
		// The step z -= (z*z - x) / (2*z), written so that z*z cannot overflow.
		z -= (z - x/z) / 2
	}
	return z, nil
}

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println(Sqrt(-2))
}
