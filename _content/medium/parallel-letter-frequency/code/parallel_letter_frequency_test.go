package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// Frequency and ConcurrentFrequency are in main.go. ConcurrentFrequency calls
// Frequency for each text in its own goroutine and merges the results.

func fmtMap(m FreqMap) string {
	var items []string
	for k, v := range m {
		items = append(items, fmt.Sprintf("'%c': %d", k, v))
	}
	slices.Sort(items)
	return fmt.Sprintf("FreqMap{%s}", strings.Join(items, ", "))
}

func TestCalculateFrequencies(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			if actual := ConcurrentFrequency(tc.input); !maps.Equal(actual, tc.expected) {
				t.Fatalf("ConcurrentFrequency(%#v),\ngot: %#v,\nwant: %#v", tc.input, fmtMap(actual), fmtMap(tc.expected))
			}
		})
	}
}

func BenchmarkSequentialFrequency(b *testing.B) {
	var inputs []string
	for _, tc := range testCases {
		inputs = append(inputs, tc.input...)
	}
	input := strings.Join(inputs, "\n")
	for b.Loop() {
		Frequency(input)
	}
}

func BenchmarkConcurrentFrequency(b *testing.B) {
	var inputs []string
	for _, tc := range testCases {
		inputs = append(inputs, tc.input...)
	}
	for b.Loop() {
		ConcurrentFrequency(inputs)
	}
}
