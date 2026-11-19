package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests. A tree
// prints as (value left right), with "-" for a missing child.
func main() {
	var show func(n *Node) string
	show = func(n *Node) string {
		if n == nil {
			return "-"
		}
		return fmt.Sprintf("(%s %s %s)", n.Value, show(n.Left), show(n.Right))
	}

	for _, tc := range []struct{ preorder, inorder []string }{
		{[]string{"a"}, []string{"a"}},
		{[]string{"a", "i", "x", "f", "r"}, []string{"i", "a", "f", "x", "r"}},
		{[]string{"a", "b", "c", "d"}, []string{"d", "c", "b", "a"}},
		{[]string{"a", "b"}, []string{"b", "a", "r"}},
		{[]string{"x", "y", "z"}, []string{"a", "b", "c"}},
		{[]string{"a", "b", "a"}, []string{"b", "a", "a"}},
	} {
		tree, err := TreeFromTraversals(tc.preorder, tc.inorder)
		fmt.Printf("TreeFromTraversals(%q, %q) = %s, %v\n", tc.preorder, tc.inorder, show(tree), err)
	}
}
