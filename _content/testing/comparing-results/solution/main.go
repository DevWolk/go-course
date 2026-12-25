package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Index returns the numbers of the lines that each word of text is on, in
// increasing order and each one once. The first line has number 1.
func Index(text string) map[string][]int {
	index := map[string][]int{}
	n := 0

	for line := range strings.Lines(text) {
		n++

		for word := range strings.FieldsSeq(line) {
			if !slices.Contains(index[word], n) {
				index[word] = append(index[word], n)
			}
		}
	}

	return index
}

// Diff describes how got differs from want, in one line for every word whose
// entries differ, sorted by word:
//
//	"go": got [1], want [1 3]
//	"run": missing, want [2]
//	"stop": got [4], want no entry
//
// It returns "" when there is no difference. Nil and empty are the same, for
// the maps and for the slices in them.
func Diff(got, want map[string][]int) string {
	words := slices.Collect(maps.Keys(got))
	words = slices.AppendSeq(words, maps.Keys(want))
	slices.Sort(words)

	var lines []string

	for _, word := range slices.Compact(words) { // Compact drops repeats
		g, inGot := got[word]
		w, inWant := want[word]

		switch {
		case !inGot:
			lines = append(lines, fmt.Sprintf("%q: missing, want %v", word, w))
		case !inWant:
			lines = append(lines, fmt.Sprintf("%q: got %v, want no entry", word, g))
		case !slices.Equal(g, w):
			lines = append(lines, fmt.Sprintf("%q: got %v, want %v", word, g, w))
		}
	}

	return strings.Join(lines, "\n")
}

func main() {
	got := Index("go build\nstop\n")
	want := Index("go build\nrun\ngo test\n")

	fmt.Println("got: ", got)
	fmt.Println("want:", want)
	fmt.Println("difference:")
	fmt.Println(Diff(got, want))
}
