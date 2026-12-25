package main

import (
	"errors"
	"math"
	"runtime/debug"
	"testing"
	"time"
)

// tolerance is how far Sqrt may be from math.Sqrt.
const tolerance = 1e-9

// sqrtTimeout bounds each call, so a loop that never stops fails the test
// instead of hanging it.
const sqrtTimeout = 2 * time.Second

func TestMain(m *testing.M) {
	// An Error method that calls fmt.Sprint(e) calls itself forever. A small
	// stack limit makes that crash at once instead of using a gigabyte first.
	debug.SetMaxStack(64 << 20)
	m.Run()
}

func TestErrNegativeSqrtError(t *testing.T) {
	tests := []struct {
		e    ErrNegativeSqrt
		want string
	}{
		{ErrNegativeSqrt(-2), "cannot Sqrt negative number: -2"},
		{ErrNegativeSqrt(-0.5), "cannot Sqrt negative number: -0.5"},
		{ErrNegativeSqrt(-9), "cannot Sqrt negative number: -9"},
	}

	for _, tt := range tests {
		if got := tt.e.Error(); got != tt.want {
			t.Errorf("ErrNegativeSqrt(%v).Error() = %q, want %q", float64(tt.e), got, tt.want)
		}
	}
}

func TestSqrtNegative(t *testing.T) {
	for _, x := range []float64{-2, -0.5, -9} {
		_, err := callSqrt(t, x)
		if err == nil {
			t.Errorf("Sqrt(%v) returned a nil error, want ErrNegativeSqrt(%v)", x, x)
			continue
		}

		var e ErrNegativeSqrt
		if !errors.As(err, &e) {
			t.Errorf("Sqrt(%v) returned an error of type %T, want ErrNegativeSqrt", x, err)
			continue
		}

		if float64(e) != x {
			t.Errorf("Sqrt(%v) returned ErrNegativeSqrt(%v), want ErrNegativeSqrt(%v)", x, float64(e), x)
		}
	}
}

func TestSqrt(t *testing.T) {
	for _, x := range []float64{1, 2, 3, 4, 9, 0.25, 0.01, 100, 12345.678, 1e6, 1e-6} {
		got, err := callSqrt(t, x)
		if err != nil {
			t.Errorf("Sqrt(%v) returned error %q, want nil: only negative numbers are an error", x, err)
			continue
		}

		if want := math.Sqrt(x); math.Abs(got-want) > tolerance {
			t.Errorf("Sqrt(%v) = %v, want within 1e-9 of %v", x, got, want)
		}
	}
}

func TestSqrtZero(t *testing.T) {
	if _, err := callSqrt(t, 0); err != nil {
		t.Errorf("Sqrt(0) returned error %q, want nil: only negative numbers are an error", err)
	}
}

// callSqrt calls Sqrt(x) and stops the test if it does not return in time.
func callSqrt(t *testing.T, x float64) (float64, error) {
	t.Helper()

	type result struct {
		z   float64
		err error
	}

	done := make(chan result, 1)

	go func() {
		z, err := Sqrt(x)
		done <- result{z, err}
	}()

	select {
	case r := <-done:
		return r.z, r.err
	case <-time.After(sqrtTimeout):
		t.Fatalf("Sqrt(%v) did not return within %v: end the loop once z changes by less than a small amount, such as 1e-10; it may never stop changing completely", x, sqrtTimeout)
		return 0, nil
	}
}
