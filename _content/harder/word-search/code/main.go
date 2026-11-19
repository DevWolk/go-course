package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	line := []string{"clojurermt"}
	found, err := Solve([]string{"clojure"}, line)
	fmt.Printf("Solve([clojure], %q) = %v, %v\n", line, found, err)

	missing := []string{"jefblpepre"}
	found, err = Solve([]string{"clojure"}, missing)
	fmt.Printf("Solve([clojure], %q) = %v, %v\n", missing, found, err)

	grid := []string{
		"jefblpepre",
		"camdcimgtc",
		"oivokprjsm",
		"pbwasqroua",
		"rixilelhrs",
		"wolcqlirpc",
		"screeaumgr",
		"alxhpburyi",
		"jalaycalmp",
		"clojurermt",
	}
	fmt.Println("grid:")
	for _, row := range grid {
		fmt.Println(row)
	}
	for _, words := range [][]string{
		{"elixir", "clojure"},
		{"ecmascript", "rust"},
		{"java", "lua", "lisp", "ruby"},
		{"clojure", "haskell"},
	} {
		found, err := Solve(words, grid)
		fmt.Printf("Solve(%v, grid) = %v, %v\n", words, found, err)
	}
}
