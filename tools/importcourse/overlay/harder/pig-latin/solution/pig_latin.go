package main

import "strings"

// Sentence translates each word of a sentence into Pig Latin.
func Sentence(sentence string) string {
	words := strings.Fields(sentence)
	for i, word := range words {
		n := consonants(word)
		words[i] = word[n:] + word[:n] + "ay"
	}
	return strings.Join(words, " ")
}

// consonants returns how many letters at the start of word move to its end.
func consonants(word string) int {
	if strings.HasPrefix(word, "xr") || strings.HasPrefix(word, "yt") {
		return 0
	}
	for i, letter := range word {
		switch letter {
		case 'a', 'e', 'i', 'o':
			return i
		case 'u':
			if strings.HasSuffix(word[:i], "q") {
				return i + 1 // "qu" moves as one consonant
			}
			return i
		case 'y':
			if i > 0 { // a vowel, except at the start of the word
				return i
			}
		}
	}
	return 0
}
