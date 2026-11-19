package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, phrase := range []string{
		"one fish two fish red fish blue fish",
		"one,\ntwo,\nthree",
		"car: carpet as java: javascript!!&@$%^&",
		"go Go GO Stop stop",
		"'First: don't laugh. Then: don't cry. You're getting it.'",
	} {
		fmt.Printf("WordCount(%q) = %v\n", phrase, WordCount(phrase))
	}
}
