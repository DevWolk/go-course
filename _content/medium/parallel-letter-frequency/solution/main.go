package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// FreqMap records the frequency of each rune in a given text.
type FreqMap map[rune]int

// Frequency counts the frequency of each letter in a given text, in lower
// case, and returns this data as a FreqMap. Digits, white space and
// punctuation are not counted.
func Frequency(text string) FreqMap {
	frequencies := FreqMap{}
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) {
			frequencies[r]++
		}
	}
	return frequencies
}

// ConcurrentFrequency counts the frequency of each letter in the given
// strings, counting each string in its own goroutine.
func ConcurrentFrequency(texts []string) FreqMap {
	// Room for every result, so no goroutine waits for the merge loop.
	results := make(chan FreqMap, len(texts))

	var wg sync.WaitGroup
	for _, text := range texts {
		wg.Go(func() { results <- Frequency(text) })
	}

	wg.Wait()
	close(results)

	total := FreqMap{}
	for freqs := range results {
		for letter, n := range freqs {
			total[letter] += n
		}
	}

	return total
}

func main() {
	f := ConcurrentFrequency([]string{"Hello,", "World!"})
	for _, r := range slices.Sorted(maps.Keys(f)) {
		fmt.Printf("%c=%d ", r, f[r])
	}
	fmt.Println()
}
