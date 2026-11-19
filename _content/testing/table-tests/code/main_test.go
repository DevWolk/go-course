package main

import "testing"

// TestAbbrev runs every row of abbrevTests as a subtest named after the row.
func TestAbbrev(t *testing.T) {
	for _, tt := range abbrevTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Abbrev(tt.s, tt.limit); got != tt.want {
				t.Errorf("Abbrev(%q, %d) = %q, want %q", tt.s, tt.limit, got, tt.want)
			}
		})
	}
}
