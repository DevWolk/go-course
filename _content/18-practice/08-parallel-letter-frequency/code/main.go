package main

import (
	"fmt"
	"maps"
	"slices"
)

// FreqMap records the frequency of each rune in a given text.
type FreqMap map[rune]int

// Frequency counts the frequency of each rune in a given text and returns this
// data as a FreqMap.
func Frequency(text string) FreqMap {
	return nil // TODO: count letters; ignore case, digits, white space and punctuation
}

// ConcurrentFrequency counts the frequency of each rune in the given strings,
// by making use of concurrency.
func ConcurrentFrequency(texts []string) FreqMap {
	return nil // TODO: call Frequency for each text in its own goroutine and merge the results
}

func main() {
	f := ConcurrentFrequency([]string{"Hello,", "World!"})
	for _, r := range slices.Sorted(maps.Keys(f)) {
		fmt.Printf("%c=%d ", r, f[r])
	}
	fmt.Println()
}
