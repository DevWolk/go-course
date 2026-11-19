package main

import "fmt"

// IsIsogram reports whether word has no repeating letter. Letter case does
// not matter; spaces and hyphens may repeat.
func IsIsogram(word string) bool {
	return false // TODO: return false only if a letter repeats
}

func main() {
	for _, w := range []string{"lumberjacks", "six-year-old", "isograms"} {
		fmt.Println(w, IsIsogram(w))
	}
}
