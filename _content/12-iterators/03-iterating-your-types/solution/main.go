package main

import (
	"fmt"
	"iter"
)

// Tree is a binary search tree of ints. The zero value is an empty tree.
type Tree struct {
	root *node
}

type node struct {
	value       int
	left, right *node // values < value go left, values >= value go right
}

// Insert adds v to the tree. A value can be added more than once.
func (t *Tree) Insert(v int) {
	p := &t.root
	for *p != nil {
		if v < (*p).value {
			p = &(*p).left
		} else {
			p = &(*p).right
		}
	}

	*p = &node{value: v}
}

// All returns an iterator over the values in ascending order.
func (t *Tree) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		t.root.ascend(yield)
	}
}

// Backward returns an iterator over the values in descending order.
func (t *Tree) Backward() iter.Seq[int] {
	return func(yield func(int) bool) {
		t.root.descend(yield)
	}
}

// ascend calls yield for each value under n in ascending order. It returns
// false as soon as yield does, so that every caller up the recursion stops
// as well.
func (n *node) ascend(yield func(int) bool) bool {
	if n == nil {
		return true
	}

	return n.left.ascend(yield) && yield(n.value) && n.right.ascend(yield)
}

// descend is ascend in the opposite order.
func (n *node) descend(yield func(int) bool) bool {
	if n == nil {
		return true
	}

	return n.right.descend(yield) && yield(n.value) && n.left.descend(yield)
}

func main() {
	var t Tree
	for _, v := range []int{50, 30, 70, 20, 40, 60, 80} {
		t.Insert(v)
	}

	for v := range t.All() {
		fmt.Print(v, " ")
	}

	fmt.Println()

	// The three largest values. This loop panics if Backward keeps calling
	// yield after it returned false.
	n := 0
	for v := range t.Backward() {
		fmt.Print(v, " ")

		n++
		if n == 3 {
			break
		}
	}

	fmt.Println()
}
