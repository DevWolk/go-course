package main

import "fmt"

// main parses a few graphs from the tests and prints their parts.
func main() {
	for _, input := range []string{
		"graph {\n    a [color=green];\n}",
		"graph {\n    a -- b -- c -- d [style=dotted];\n}",
		"graph {\n    [foo=1];\n    [title=\"Testing Attrs\"];\n    a [color=green];\n    b [label=\"Beta!\"];\n    b -- c;\n    a -- b [color=blue];\n    [bar=true];\n}",
		"graphical {\n}",
		"graph {\n    a --;\n}",
		"graph {\n    a [name];\n}",
	} {
		fmt.Printf("Parse(%q)\n", input)
		g, err := Parse(input)
		if err != nil || g == nil {
			fmt.Printf("  = %v, %v\n", g, err)
			continue
		}
		fmt.Printf("  nodes: %v\n  edges: %v\n  attrs: %v\n", g.nodes, g.edges, g.attrs)
	}
}
