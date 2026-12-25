package main

import "testing"

// TestAllColorCodes checks every color; Exercism's tests check three.
func TestAllColorCodes(t *testing.T) {
	colors := []string{"black", "brown", "red", "orange", "yellow", "green", "blue", "violet", "grey", "white"}
	for want, color := range colors {
		if got := ColorCode(color); got != want {
			t.Errorf("ColorCode(%q) = %d, want %d", color, got, want)
		}
	}
}
