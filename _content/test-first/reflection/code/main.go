package main

import "fmt"

// main walks a few values like the ones in the tests and prints the strings
// walk passes to its function.
func main() {
	type profile struct {
		Age  int
		City string
	}

	inputs := []struct {
		name  string
		value any
	}{
		{"a struct", struct{ Name, City string }{"Chris", "London"}},
		{"a nested struct", struct {
			Name    string
			Profile profile
		}{"Chris", profile{33, "London"}}},
		{"a pointer to a struct", &profile{33, "London"}},
		{"a slice", []profile{{33, "London"}, {34, "Reykjavík"}}},
		{"a map", map[string]string{"Cow": "Moo"}},
		{"a function", func() (profile, profile) { return profile{33, "Berlin"}, profile{34, "Katowice"} }},
	}

	for _, in := range inputs {
		var got []string

		walk(in.value, func(s string) { got = append(got, s) })
		fmt.Printf("walk(%s) found %q\n", in.name, got)
	}
}
