package main

import (
	"fmt"
	"strings"
)

// main builds trees from the tests and calls the exercise's methods on them.
// A tree prints as (root children...), like the String method in the
// starting code; show stops at a depth of 10 in case a tree loops.
func main() {
	var show func(t *Tree, depth int) string
	show = func(t *Tree, depth int) string {
		switch {
		case t == nil:
			return "nil"
		case depth == 0:
			return "..."
		case len(t.Children()) == 0:
			return t.Value()
		}
		parts := []string{t.Value()}
		for _, child := range t.Children() {
			parts = append(parts, show(child, depth-1))
		}
		return "(" + strings.Join(parts, " ") + ")"
	}

	small := New("parent", New("x"), New("sibling"))
	fmt.Printf("small = %s\n", show(small, 10))
	fmt.Printf("small.Value() = %q\n", small.Value())
	fmt.Printf("len(small.Children()) = %d\n", len(small.Children()))

	// Each call gets a fresh tree: FromPov may change the tree it runs on.
	family := func() *Tree {
		return New("grandparent",
			New("parent", New("x", New("kid-0"), New("kid-1")), New("sibling-0"), New("sibling-1")),
			New("uncle", New("cousin-0"), New("cousin-1")))
	}
	fmt.Printf("family = %s\n", show(family(), 10))
	fmt.Printf("family.FromPov(%q) = %s\n", "x", show(family().FromPov("x"), 10))
	fmt.Printf("family.FromPov(%q) = %s\n", "nonexistent", show(family().FromPov("nonexistent"), 10))
	fmt.Printf("family.PathTo(%q, %q) = %q\n", "x", "cousin-1", family().PathTo("x", "cousin-1"))
	fmt.Printf("family.PathTo(%q, %q) = %q\n", "x", "sibling-1", family().PathTo("x", "sibling-1"))
	fmt.Printf("family.PathTo(%q, %q) = %q\n", "x", "nonexistent", family().PathTo("x", "nonexistent"))
}
