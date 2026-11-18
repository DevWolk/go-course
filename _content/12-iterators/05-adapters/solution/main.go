package main

import (
	"fmt"
	"iter"
	"strings"
)

// Filter returns an iterator over the values of seq for which keep returns
// true. It reads seq only while its own caller asks for values.
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Map returns an iterator over f(v) for each value v of seq. It reads seq
// only while its own caller asks for values.
func Map[V, W any](seq iter.Seq[V], f func(V) W) iter.Seq[W] {
	return func(yield func(W) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func main() {
	text := "# settings\nunits = metric\n\n# display\nbacklight = auto\n"

	// Trim every line, then drop blank lines and comments. Each line goes
	// through both steps before the next line is read.
	isSetting := func(s string) bool { return s != "" && !strings.HasPrefix(s, "#") }

	for line := range Filter(Map(strings.Lines(text), strings.TrimSpace), isSetting) {
		key, value, _ := strings.Cut(line, " = ")
		fmt.Printf("%s -> %s\n", key, value)
	}
}
