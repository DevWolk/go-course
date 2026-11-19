package main

import (
	"strings"
	"testing"
)

// The same benchmarks as go test runs them:
//
//	go test -bench=. -benchmem
func BenchmarkJoinPlus(b *testing.B) {
	parts := strings.Fields(strings.Repeat("lap ", 100)) // setup, not measured

	for b.Loop() {
		joinPlus(parts)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	parts := strings.Fields(strings.Repeat("lap ", 100))

	for b.Loop() {
		joinBuilder(parts)
	}
}
