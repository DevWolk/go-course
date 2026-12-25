package main

import "testing"

func BenchmarkTotals(b *testing.B) {
	lines := makeLines(1000)

	for b.Loop() {
		totals(lines)
	}
}
