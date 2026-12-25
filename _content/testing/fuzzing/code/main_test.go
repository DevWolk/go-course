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

// TestJoinSplitBackslash checks fields with a backslash in other places than
// the end of the line, where the fuzzer found one.
func TestJoinSplitBackslash(t *testing.T) {
	tests := []struct {
		name   string
		fields []string
	}{
		{name: "before a letter", fields: []string{`C:\temp`, "Berlin"}},
		{name: "at the end of the first field", fields: []string{`C:\`, "Berlin"}},
		{name: "before a comma", fields: []string{`a\,b`, "Berlin"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line := Join(tt.fields)

			got, err := Split(line)
			if err != nil {
				t.Fatalf("Split(%q) returned error %v; Join(%q) built that line", line, err, tt.fields)
			}

			if !slices.Equal(got, tt.fields) {
				t.Errorf("Split(%q) = %q, want %q. Join built that line: it should put a backslash "+
					"in front of a backslash in a field, as it does for a comma.", line, got, tt.fields)
			}
		})
	}
}
