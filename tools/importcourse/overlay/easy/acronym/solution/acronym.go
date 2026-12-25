package main

import (
	"strings"
	"unicode"
)

// Abbreviate returns the first letter of every word of s in upper case.
// Whitespace and hyphens separate words; other punctuation is ignored.
func Abbreviate(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || unicode.IsSpace(r)
	})

	var b strings.Builder
	for _, word := range words {
		for _, r := range word {
			if unicode.IsLetter(r) {
				b.WriteRune(unicode.ToUpper(r))
				break
			}
		}
	}
	return b.String()
}
