package main

import "fmt"

// Abbrev shortens s to at most limit characters (runes). A shortened string
// ends with "…", which counts as one of the limit characters. limit must be
// at least 1.
func Abbrev(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}

	return string(r[:limit-1]) + "…"
}

// abbrevTests is the table that TestAbbrev in main_test.go runs.
var abbrevTests = []struct {
	name  string
	s     string
	limit int
	want  string
}{
	{name: "short string", s: "go", limit: 5, want: "go"},
	{name: "exactly limit characters", s: "hello", limit: 5, want: "hello"},
	{name: "longer than limit", s: "gopher", limit: 4, want: "gop…"},
	{name: "limit 1", s: "gopher", limit: 1, want: "…"},
	{name: "non-ASCII letters", s: "héllo wörld", limit: 5, want: "héll…"},
	{name: "empty string", s: "", limit: 3, want: ""},
}

func main() {
	for _, s := range []string{"Forerunner", "Fēnix", "Venu"} {
		fmt.Printf("Abbrev(%q, 5) = %q\n", s, Abbrev(s, 5))
	}
}
