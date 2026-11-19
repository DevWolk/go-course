package main

import (
	"fmt"
	"strings"
)

// IsIsogram reports whether word has no repeating letter. Letter case does
// not matter; spaces and hyphens may repeat.
func IsIsogram(word string) bool {
	lowerWord := strings.ToLower(word)
	for i, r := range lowerWord {
		if r != ' ' && r != '-' && i < strings.LastIndex(lowerWord, string(r)) {
			return false
		}
	}
	return true
}

func main() {
	for _, w := range []string{"lumberjacks", "six-year-old", "isograms"} {
		fmt.Println(w, IsIsogram(w))
	}
}
