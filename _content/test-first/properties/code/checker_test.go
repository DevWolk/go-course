package main

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const sharedMistake = "the two functions make the same mistake, so the round trip still works. " +
	"Also check that toRoman(n) never has a symbol four times in a row, here "

// TestYourTestCatchesBugs runs testRomanProperties with broken pairs of
// converters. For each of them, your test has to report a failure.
func TestYourTestCatchesBugs(t *testing.T) {
	bugs := []struct {
		name     string // what is wrong with the pair
		toRoman  func(uint16) string
		toArabic func(string) uint16
		hint     string
	}{
		{
			name:     "ConvertToArabic adds up the symbols, so it reads IV as 6",
			toRoman:  ConvertToRoman,
			toArabic: addSymbols,
			hint:     "check that toArabic(toRoman(n)) gives back n",
		},
		{
			name:     "ConvertToRoman ignores the thousands",
			toRoman:  withoutThousands,
			toArabic: ConvertToArabic,
			hint:     "check the round trip for numbers from 1 to 3999, not only small ones",
		},
		{
			name:     "both write 4 as IIII and 9 as VIIII",
			toRoman:  romanWithout("IV", "IX"),
			toArabic: ConvertToArabic,
			hint:     sharedMistake + "IIII",
		},
		{
			name:     "both write 40 as XXXX and 90 as LXXXX",
			toRoman:  romanWithout("XL", "XC"),
			toArabic: ConvertToArabic,
			hint:     sharedMistake + "XXXX",
		},
		{
			name:     "both write 400 as CCCC and 900 as DCCCC",
			toRoman:  romanWithout("CD", "CM"),
			toArabic: ConvertToArabic,
			hint:     sharedMistake + "CCCC",
		},
	}

	for _, bug := range bugs {
		t.Run(bug.name, func(t *testing.T) {
			r := record(func(tb testing.TB) { testRomanProperties(tb, bug.toRoman, bug.toArabic) })

			switch {
			case r == nil:
				t.Fatal("testRomanProperties did not return within 10 seconds")
			case r.unsupported != "":
				t.Fatal(r.unsupported)
			case !r.failed:
				t.Errorf("your test passes for a pair where %s; it should fail. Hint: %s. "+
					"If your properties skip numbers above 3999, most random inputs are wasted: "+
					"generate numbers from 1 to 3999 with Config.Values.", bug.name, bug.hint)
			case r.panic == nil && len(r.msgs) == 0:
				t.Errorf("your test fails for a pair where %s, but prints no message. "+
					"Report the error from quick.Check with t.Error or t.Errorf.", bug.name)
			}
		})
	}
}

var symbolValues = map[rune]uint16{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}

// addSymbols adds up the values of the symbols and ignores subtraction.
func addSymbols(roman string) uint16 {
	var n uint16
	for _, r := range roman {
		n += symbolValues[r]
	}

	return n
}

func withoutThousands(n uint16) string {
	return ConvertToRoman(n % 1000)
}

// romanWithout returns a converter that does not know the given subtractive
// pairs: without IV, 4 is IIII. ConvertToArabic reads IIII as 4.
func romanWithout(pairs ...string) func(uint16) string {
	return func(n uint16) string {
		var b strings.Builder

		for _, numeral := range allRomanNumerals {
			if slices.Contains(pairs, numeral.Symbol) {
				continue
			}

			for n >= numeral.Value {
				b.WriteString(numeral.Symbol)
				n -= numeral.Value
			}
		}

		return b.String()
	}
}

// recorder stands in for *testing.T when the checker runs your code. It
// records what your code reports instead of failing the real test.
type recorder struct {
	testing.TB // left nil: methods not defined below are not supported

	failed      bool
	msgs        []string // from Error, Errorf, Fatal and Fatalf
	panic       any      // a panic that ended the call
	unsupported string   // set when your code called a method the recorder lacks
}

func (r *recorder) Helper()                   {}
func (r *recorder) Name() string              { return "recorder" }
func (r *recorder) Log(...any)                {}
func (r *recorder) Logf(string, ...any)       {}
func (r *recorder) Fail()                     { r.failed = true }
func (r *recorder) Failed() bool              { return r.failed }
func (r *recorder) FailNow()                  { r.failed = true; runtime.Goexit() }
func (r *recorder) Error(args ...any)         { r.report(fmt.Sprint(args...)) }
func (r *recorder) Fatal(args ...any)         { r.report(fmt.Sprint(args...)); runtime.Goexit() }
func (r *recorder) Errorf(f string, a ...any) { r.report(fmt.Sprintf(f, a...)) }
func (r *recorder) Fatalf(f string, a ...any) { r.report(fmt.Sprintf(f, a...)); runtime.Goexit() }

func (r *recorder) report(msg string) {
	r.failed = true
	r.msgs = append(r.msgs, msg)
}

// record runs f with a recorder in a new goroutine, as the testing package
// runs a test, so that Fatal can end it with runtime.Goexit. It returns nil
// when f does not return within 10 seconds.
func record(f func(testing.TB)) *recorder {
	r := &recorder{}
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer func() {
			p := recover()
			if p == nil {
				return
			}

			if err, ok := p.(runtime.Error); ok && strings.Contains(err.Error(), "nil pointer dereference") {
				r.unsupported = "your test called a testing.TB method that the checker does not support; " +
					"use Errorf, Error, Fatalf, Fatal, Logf or Log"

				return
			}

			r.failed = true
			r.panic = p
		}()

		f(r)
	}()

	select {
	case <-done:
		return r
	case <-time.After(10 * time.Second):
		return nil
	}
}
