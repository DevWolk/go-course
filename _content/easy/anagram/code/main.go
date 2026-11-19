package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, tc := range []struct {
		subject    string
		candidates []string
	}{
		{"diaper", []string{"hello", "world", "zombies", "pants"}},
		{"solemn", []string{"lemons", "cherry", "melons"}},
		{"nose", []string{"Eons", "ONES"}},
		{"Orchestra", []string{"cashregister", "Carthorse", "radishes"}},
	} {
		fmt.Printf("Detect(%q, %q) = %q\n", tc.subject, tc.candidates, Detect(tc.subject, tc.candidates))
	}
}
