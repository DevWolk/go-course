package main

import "testing"

var fibonacciNumbers = []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89, 144, 233, 377, 610}

func TestFibonacci(t *testing.T) {
	f := fibonacci()
	for i, want := range fibonacciNumbers {
		if got := f(); got != want {
			t.Fatalf("call %d of f() returned %d, want %d (the sequence is %v)", i+1, got, want, fibonacciNumbers)
		}
	}
}

func TestFibonacciClosuresAreIndependent(t *testing.T) {
	f, g := fibonacci(), fibonacci()
	for i, want := range fibonacciNumbers[:8] {
		if got := f(); got != want {
			t.Fatalf("call %d of the first closure returned %d, want %d", i+1, got, want)
		}

		if got := g(); got != want {
			t.Fatalf("call %d of a second closure returned %d, want %d: each closure needs its own state, kept inside fibonacci", i+1, got, want)
		}
	}
}
