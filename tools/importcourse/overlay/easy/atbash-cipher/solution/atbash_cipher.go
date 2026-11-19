package main

import (
	"regexp"
	"strings"
)

var alphabet = "abcdefghijklmnopqrstuvwxyz"

var (
	reChunk     = regexp.MustCompile(".{1,5}")
	reNormalize = regexp.MustCompile("[^a-z0-9]")
)

func Atbash(s string) string {
	return chunk(convert(normalize(s)))
}

func chunk(s string) string {
	value := reChunk.FindAllString(s, -1)
	return strings.Join(value, " ")
}

func convert(s string) string {
	key := reverse(alphabet)
	inputSlice := strings.Split(s, "")
	originalSlice := strings.Split(alphabet, "")
	reversedSlice := strings.Split(key, "")
	var result strings.Builder
	for i := range len(s) {
		char := inputSlice[i]
		index := indexOf(originalSlice, char)
		if index > -1 {
			result.WriteString(reversedSlice[index])
		} else {
			result.WriteString(char)
		}
	}
	return result.String()
}

func normalize(s string) string {
	return reNormalize.ReplaceAllString(strings.ToLower(s), "")
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func indexOf(slice []string, s string) int {
	for p, v := range slice {
		if v == s {
			return p
		}
	}
	return -1
}
