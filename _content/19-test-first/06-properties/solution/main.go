package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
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
	// Roman numerals cover 1 to 3999, so every input comes from that range.
	config := &quick.Config{
		MaxCount: 1000,
		Values: func(args []reflect.Value, r *rand.Rand) {
			args[0] = reflect.ValueOf(uint16(r.Intn(3999) + 1))
		},
	}

	roundTrip := func(n uint16) bool {
		return toArabic(toRoman(n)) == n
	}
	if err := quick.Check(roundTrip, config); err != nil {
		t.Errorf("toArabic(toRoman(n)) != n: %v", err)
	}

	noFourInARow := func(n uint16) bool {
		roman := toRoman(n)
		for _, s := range []string{"IIII", "XXXX", "CCCC", "MMMM"} {
			if strings.Contains(roman, s) {
				return false
			}
		}

		return true
	}
	if err := quick.Check(noFourInARow, config); err != nil {
		t.Errorf("toRoman(n) has a symbol four times in a row: %v", err)
	}
}

func main() {
	for _, n := range []uint16{4, 1984, 3999} {
		r := ConvertToRoman(n)
		fmt.Println(n, r, ConvertToArabic(r))
	}
}
