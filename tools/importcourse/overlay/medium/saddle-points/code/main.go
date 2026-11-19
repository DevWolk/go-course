package main

import "fmt"

// main builds a few matrices from the tests and prints their saddle points.
func main() {
	inputs := []string{
		"9 8 7\n5 3 2\n6 6 7",
		"1 2 3\n3 1 2\n2 3 1",
		"4 5 4\n3 5 5\n1 5 4",
		"2 5 3 5",
	}
	for _, s := range inputs {
		m, err := New(s)
		if err != nil {
			fmt.Printf("New(%q) error: %v\n", s, err)
			continue
		}

		fmt.Printf("New(%q).Saddle() = %v\n", s, m.Saddle())
	}
}
