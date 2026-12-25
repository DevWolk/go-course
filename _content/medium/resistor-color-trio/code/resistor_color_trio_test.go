package main

import "testing"

func TestLabel(t *testing.T) {
	for _, tc := range labelTestCases {
		t.Run(tc.description, func(t *testing.T) {
			actual := Label(tc.input)

			if actual != tc.expected {
				t.Fatalf("Label(%+q) = %q, want %q", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestLabelIsWholeNumber(t *testing.T) {
	input := []string{"orange", "orange", "red"}
	if got, want := Label(input), "3300 ohms"; got != want {
		t.Fatalf("Label(%+q) = %q, want %q", input, got, want)
	}
}

// labelBench is intended to be used in BenchmarkLabel to avoid compiler optimizations.
var labelBench string

func BenchmarkLabel(b *testing.B) {
	for b.Loop() {
		for _, tc := range labelTestCases {
			labelBench = Label(tc.input)
		}
	}
}
