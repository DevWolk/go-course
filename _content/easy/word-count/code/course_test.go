package main

import (
	"maps"
	"testing"
)

func TestUnderscoreSeparatesWords(t *testing.T) {
	const phrase = "a _really_ good_day"
	want := Frequency{"a": 1, "really": 1, "good": 1, "day": 1}
	if got := WordCount(phrase); !maps.Equal(got, want) {
		t.Errorf("WordCount(%q)\n got: %v\nwant: %v\nan underscore is punctuation and separates words", phrase, got, want)
	}
}
