package main

import (
	"regexp"
	"strings"
)

// Frequency is a map of the frequency of occurrence keyed to the unique word.
type Frequency map[string]int

// WordCount returns the map of frequency of words based on the input phrase.
func WordCount(phrase string) Frequency {
	freq := Frequency{}
	for word := range strings.FieldsSeq(normalize(phrase)) {
		word = strings.Trim(word, "'")
		if word != "" {
			freq[word]++
		}
	}
	return freq
}

// reNormalize matches what separates words. Apostrophes can be part of a word;
// \w would not do for the rest, because it includes the underscore.
var reNormalize = regexp.MustCompile(`[^a-z0-9']`)

func normalize(phrase string) string {
	phrase = strings.ToLower(phrase)
	return reNormalize.ReplaceAllLiteralString(phrase, " ")
}
