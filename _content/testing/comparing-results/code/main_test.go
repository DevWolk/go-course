package main

import (
	"strings"
	"testing"
)

func TestIndex(t *testing.T) {
	got := Index("go build\nrun\ngo go test\n")
	want := map[string][]int{"build": {1}, "go": {1, 3}, "run": {2}, "test": {3}}

	if diff := Diff(got, want); diff != "" {
		t.Errorf("Index(text) returned a wrong index:\n%s", diff)
	}
}

func TestDiff(t *testing.T) {
	tests := []struct {
		name string
		got  map[string][]int
		want map[string][]int
		diff string
	}{
		{
			name: "equal",
			got:  map[string][]int{"go": {1, 3}, "run": {2}},
			want: map[string][]int{"run": {2}, "go": {1, 3}},
		},
		{
			name: "nil map and empty map",
			got:  nil,
			want: map[string][]int{},
		},
		{
			name: "nil slice and empty slice",
			got:  map[string][]int{"go": nil},
			want: map[string][]int{"go": {}},
		},
		{
			name: "other line numbers",
			got:  map[string][]int{"go": {1}, "run": {2}},
			want: map[string][]int{"go": {1, 3}, "run": {2}},
			diff: `"go": got [1], want [1 3]`,
		},
		{
			name: "same line numbers in another order",
			got:  map[string][]int{"go": {3, 1}},
			want: map[string][]int{"go": {1, 3}},
			diff: `"go": got [3 1], want [1 3]`,
		},
		{
			name: "a missing word",
			got:  map[string][]int{"go": {1, 3}},
			want: map[string][]int{"go": {1, 3}, "run": {2}},
			diff: `"run": missing, want [2]`,
		},
		{
			name: "a word too many",
			got:  map[string][]int{"go": {1, 3}, "stop": {4}},
			want: map[string][]int{"go": {1, 3}},
			diff: `"stop": got [4], want no entry`,
		},
		{
			name: "a missing word with an empty slice",
			got:  nil,
			want: map[string][]int{"go": {}},
			diff: `"go": missing, want []`,
		},
		{
			name: "a word too many with an empty slice",
			got:  map[string][]int{"go": nil},
			want: nil,
			diff: `"go": got [], want no entry`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := strings.TrimSpace(Diff(tt.got, tt.want)); diff != tt.diff {
				t.Errorf("Diff(got, want) returned\n%s\nwant\n%s\nfor got = %#v\nand want = %#v",
					orNothing(diff), orNothing(tt.diff), tt.got, tt.want)
			}
		})
	}
}

// TestDiffSorted calls Diff with many differences: the order of range over a
// map is random, so unsorted lines would come out in the wanted order only by
// chance.
func TestDiffSorted(t *testing.T) {
	got := map[string][]int{"build": {1}, "clean": {2}, "doc": {3}, "env": {4}, "go": {7}, "go!": {8}, "vet": {5}, "work": {6}}
	want := map[string][]int{"doc": {8}, "env": {9}, "fix": {1}, "fmt": {2}, "get": {3}}

	lines := strings.Join([]string{
		`"build": got [1], want no entry`,
		`"clean": got [2], want no entry`,
		`"doc": got [3], want [8]`,
		`"env": got [4], want [9]`,
		`"fix": missing, want [1]`,
		`"fmt": missing, want [2]`,
		`"get": missing, want [3]`,
		`"go": got [7], want no entry`,
		`"go!": got [8], want no entry`,
		`"vet": got [5], want no entry`,
		`"work": got [6], want no entry`,
	}, "\n")

	if diff := strings.TrimSpace(Diff(got, want)); diff != lines {
		t.Errorf("Diff(got, want) returned\n%s\nwant one line per word, sorted by word:\n%s", orNothing(diff), lines)
	}
}

// orNothing makes an empty string visible in a message.
func orNothing(s string) string {
	if s == "" {
		return `"" (no difference)`
	}

	return s
}
