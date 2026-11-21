package main

import (
	"fmt"
	"strings"
)

// IsIsogram reports whether word has no repeating letter. Letter case does
// not matter; spaces and hyphens may repeat.
func IsIsogram(word string) bool {
	seen := map[rune]bool{}
	for _, r := range strings.ToLower(word) {
		if r == ' ' || r == '-' {
			continue
		}
		if seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}

func main() {
	for _, w := range []string{"lumberjacks", "six-year-old", "isograms"} {
		fmt.Println(w, IsIsogram(w))
	}
}
