package main

import (
	"fmt"
	"testing"
)

// The example-based tests that ConvertToRoman and ConvertToArabic grew from.
var cases = []struct {
	arabic uint16
	roman  string
}{
	{1, "I"}, {2, "II"}, {3, "III"}, {4, "IV"}, {5, "V"}, {6, "VI"},
	{9, "IX"}, {10, "X"}, {14, "XIV"}, {39, "XXXIX"}, {40, "XL"}, {47, "XLVII"},
	{49, "XLIX"}, {50, "L"}, {90, "XC"}, {100, "C"}, {400, "CD"}, {500, "D"},
	{798, "DCCXCVIII"}, {900, "CM"}, {1000, "M"}, {1006, "MVI"}, {1984, "MCMLXXXIV"},
	{2014, "MMXIV"}, {3999, "MMMCMXCIX"},
}

func TestConvertToRoman(t *testing.T) {
	for _, c := range cases {
		t.Run(fmt.Sprint(c.arabic), func(t *testing.T) {
			if got := ConvertToRoman(c.arabic); got != c.roman {
				t.Errorf("ConvertToRoman(%d) = %q, want %q", c.arabic, got, c.roman)
			}
		})
	}
}

func TestConvertToArabic(t *testing.T) {
	for _, c := range cases {
		t.Run(c.roman, func(t *testing.T) {
			if got := ConvertToArabic(c.roman); got != c.arabic {
				t.Errorf("ConvertToArabic(%q) = %d, want %d", c.roman, got, c.arabic)
			}
		})
	}
}

// TestRomanProperties is the test you would normally write in this file. Its
// body is testRomanProperties in main.go.
func TestRomanProperties(t *testing.T) {
	testRomanProperties(t, ConvertToRoman, ConvertToArabic)
}
