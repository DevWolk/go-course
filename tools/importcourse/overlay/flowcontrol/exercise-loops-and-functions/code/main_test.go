package main

import (
	"math"
	"testing"
	"time"
)

// tolerance is how far Sqrt may be from math.Sqrt.
const tolerance = 1e-9

// sqrtTimeout bounds each call, so a loop that never stops fails the test
// instead of hanging it.
const sqrtTimeout = 2 * time.Second

func TestSqrt(t *testing.T) {
	for _, x := range []float64{1, 2, 3, 4, 9, 0.25, 0.01, 100, 12345.678, 1e6, 1e-6} {
		got, ok := callSqrt(x)
		if !ok {
			t.Fatalf("Sqrt(%v) did not return within %v: end the loop once z changes by less than a small amount, such as 1e-10; it may never stop changing completely", x, sqrtTimeout)
		}

		if want := math.Sqrt(x); math.Abs(got-want) > tolerance {
			t.Errorf("Sqrt(%v) = %v, want within 1e-9 of %v", x, got, want)
		}
	}
}

// callSqrt calls Sqrt(x) and reports false if it does not return in time.
func callSqrt(x float64) (float64, bool) {
	result := make(chan float64, 1)

	go func() { result <- Sqrt(x) }()

	select {
	case z := <-result:
		return z, true
	case <-time.After(sqrtTimeout):
		return 0, false
	}
}
