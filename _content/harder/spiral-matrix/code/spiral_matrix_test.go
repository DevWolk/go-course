package main

import (
	"slices"
	"testing"
)

func TestSpiralMatrix(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			got := SpiralMatrix(tc.input)
			if !slices.EqualFunc(got, tc.expected, slices.Equal) {
				t.Fatalf("SpiralMatrix(%d)\n got: %v\nwant: %v", tc.input, got, tc.expected)
			}
		})
	}
}

func BenchmarkSpiralMatrix(b *testing.B) {
	for b.Loop() {
		for _, testCase := range testCases {
			SpiralMatrix(testCase.input)
		}
	}
}
