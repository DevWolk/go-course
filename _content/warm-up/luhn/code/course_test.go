package main

import "testing"

// Strings of length 1 or less are not valid. Spaces do not count.
func TestValidTooShort(t *testing.T) {
	for _, id := range []string{"", " ", "   "} {
		if Valid(id) {
			t.Errorf("Valid(%q) = true, want: false: strings of length 1 or less, without the spaces, are not valid", id)
		}
	}
}
