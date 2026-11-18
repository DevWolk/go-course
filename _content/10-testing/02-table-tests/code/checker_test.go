package main

import (
	"testing"
	"unicode/utf8"
)

// TestTableRows checks each row of abbrevTests against a correct Abbrev, so a
// row cannot pass by matching a bug.
func TestTableRows(t *testing.T) {
	seen := map[string]bool{}

	for i, tt := range abbrevTests {
		switch {
		case tt.name == "":
			t.Errorf("row %d has no name; give it one that says what it checks", i)
		case seen[tt.name]:
			t.Errorf("two rows are named %q; give each row its own name", tt.name)
		}

		seen[tt.name] = true

		if tt.limit < 1 {
			t.Errorf("row %q has limit %d; Abbrev needs a limit of at least 1", tt.name, tt.limit)
			continue
		}

		if want := abbrev(tt.s, tt.limit); tt.want != want {
			t.Errorf("row %q wants %q, but Abbrev(%q, %d) should return %q", tt.name, tt.want, tt.s, tt.limit, want)
		}
	}
}

// TestTableCatchesBugs runs the table against broken versions of Abbrev. For
// each of them, at least one row has to fail.
func TestTableCatchesBugs(t *testing.T) {
	bugs := []struct {
		name   string // what the broken version does
		abbrev func(s string, limit int) string
		hint   string
	}{
		{
			name: "adds … even when nothing is cut",
			abbrev: func(s string, limit int) string {
				r := []rune(s)
				if len(r) < limit {
					return s + "…"
				}

				return string(r[:limit-1]) + "…"
			},
			hint: "a string shorter than limit",
		},
		{
			name: "shortens a string that is exactly limit characters long",
			abbrev: func(s string, limit int) string {
				r := []rune(s)
				if len(r) < limit {
					return s
				}

				return string(r[:limit-1]) + "…"
			},
			hint: `a string exactly limit characters long, such as Abbrev("hello", 5)`,
		},
		{
			name: "returns limit+1 characters because it forgets that … counts",
			abbrev: func(s string, limit int) string {
				r := []rune(s)
				if len(r) <= limit {
					return s
				}

				return string(r[:limit]) + "…"
			},
			hint: `a string longer than limit, such as Abbrev("gopher", 4)`,
		},
		{
			name: "counts bytes instead of characters",
			abbrev: func(s string, limit int) string {
				if len(s) <= limit {
					return s
				}

				return s[:limit-1] + "…"
			},
			hint: `non-ASCII text, such as Abbrev("héllo", 5)`,
		},
	}

	for _, bug := range bugs {
		t.Run(bug.name, func(t *testing.T) {
			for _, tt := range abbrevTests {
				if tt.limit >= 1 && !same(bug.abbrev, tt.s, tt.limit, tt.want) {
					return // this row catches the bug
				}
			}

			t.Errorf("no row fails for an Abbrev that %s. Add a row with %s.", bug.name, bug.hint)
		})
	}
}

// same reports whether f(s, limit) returns want. A panic counts as a
// different result.
func same(f func(string, int) string, s string, limit int, want string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	return f(s, limit) == want
}

// abbrev is a correct Abbrev that does not depend on your main.go.
func abbrev(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}

	return string([]rune(s)[:limit-1]) + "…"
}
