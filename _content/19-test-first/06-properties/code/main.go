package main

import (
	"fmt"
	"strings"
	"testing"
)

type romanNumeral struct {
	Value  uint16
	Symbol string
}

// allRomanNumerals lists the symbols from the largest value down, with the
// subtractive pairs such as CM and IV between them.
var allRomanNumerals = []romanNumeral{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

// ConvertToRoman writes n, from 1 to 3999, as a Roman numeral.
func ConvertToRoman(n uint16) string {
	var b strings.Builder

	for _, numeral := range allRomanNumerals {
		for n >= numeral.Value {
			b.WriteString(numeral.Symbol)
			n -= numeral.Value
		}
	}

	return b.String()
}

// ConvertToArabic reads a Roman numeral that ConvertToRoman wrote.
func ConvertToArabic(roman string) uint16 {
	var n uint16

	for _, numeral := range allRomanNumerals {
		for strings.HasPrefix(roman, numeral.Symbol) {
			n += numeral.Value
			roman = strings.TrimPrefix(roman, numeral.Symbol)
		}
	}

	return n
}

// testRomanProperties is the body of a property-based test for a pair of
// converters that should behave like ConvertToRoman and ConvertToArabic.
// TestRomanProperties in main_test.go runs it with them; checker_test.go
// runs it with broken pairs.
func testRomanProperties(t testing.TB, toRoman func(uint16) string, toArabic func(string) uint16) {
	// TODO: check the properties with quick.Check.
}

func main() {
	for _, n := range []uint16{4, 1984, 3999} {
		r := ConvertToRoman(n)
		fmt.Println(n, r, ConvertToArabic(r))
	}
}
