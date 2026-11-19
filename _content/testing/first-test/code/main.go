package main

import (
	"fmt"
	"testing"
)

// Reverse returns s with its characters in reverse order.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}

	return string(r)
}

// testReverse is the body of a test for reverse, a function that should
// behave like Reverse. TestReverse in main_test.go runs it with Reverse;
// checker_test.go runs it with broken versions of Reverse.
func testReverse(t testing.TB, reverse func(string) string) {
	// TODO: call reverse with a few inputs and report each wrong result
	// with t.Errorf.
}

func main() {
	for _, s := range []string{"stressed", "héllo", ""} {
		fmt.Printf("Reverse(%q) = %q\n", s, Reverse(s))
	}
}
