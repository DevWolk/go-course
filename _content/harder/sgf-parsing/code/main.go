package main

import (
	"encoding/json"
	"fmt"
)

// main calls Parse on a few inputs from its tests and prints each tree as
// JSON.
func main() {
	for _, encoded := range []string{
		"",
		"(;A)",
		"(;A[B])",
		"(;A[b][c][d])",
		"(;A[B](;B[C])(;C[D]))",
		`(;A[\]])`,
	} {
		node, err := Parse(encoded)
		tree, _ := json.Marshal(node)
		fmt.Printf("Parse(%q) = %s, %v\n", encoded, tree, err)
	}
}
