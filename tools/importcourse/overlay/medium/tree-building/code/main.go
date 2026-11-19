package main

import (
	"fmt"
	"strconv"
	"strings"
)

// main builds a few trees from the tests' records and prints each tree as
// ID(children...).
func main() {
	var show func(n *Node) string
	show = func(n *Node) string {
		if n == nil {
			return "<nil>"
		}

		if len(n.Children) == 0 {
			return strconv.Itoa(n.ID)
		}

		children := make([]string, len(n.Children))
		for i, c := range n.Children {
			children[i] = show(c)
		}

		return strconv.Itoa(n.ID) + "(" + strings.Join(children, " ") + ")"
	}

	inputs := [][]Record{
		{{ID: 0, Parent: 0}},
		{{ID: 2, Parent: 0}, {ID: 1, Parent: 0}, {ID: 0, Parent: 0}},
		{
			{ID: 5, Parent: 1}, {ID: 3, Parent: 2}, {ID: 2, Parent: 0}, {ID: 4, Parent: 1},
			{ID: 1, Parent: 0}, {ID: 0, Parent: 0}, {ID: 6, Parent: 2},
		},
		{{ID: 1, Parent: 0}, {ID: 2, Parent: 0}},
	}
	for _, records := range inputs {
		root, err := Build(records)
		fmt.Printf("Build(%v) = %s, %v\n", records, show(root), err)
	}
}
