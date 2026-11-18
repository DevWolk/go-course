package main

import (
	"slices"
	"testing"
)

// FuzzJoinSplit checks that Split takes apart every line that Join builds
// from two fields.
func FuzzJoinSplit(f *testing.F) {
	f.Add("Berlin", "Paris")
	f.Add("Paris, France", "")
	f.Add("", ",,")

	f.Fuzz(func(t *testing.T, a, b string) {
		want := []string{a, b}
		line := Join(want)

		got, err := Split(line)
		if err != nil {
			t.Fatalf("Split(%q) returned error %v; Join(%q) built that line", line, err, want)
		}

		if !slices.Equal(got, want) {
			t.Errorf("Split(%q) = %q, want %q", line, got, want)
		}
	})
}
