package main

import "fmt"

// main builds a few trees from its tests and prints their sorted data.
func main() {
	fmt.Printf("NewBst(4).SortedData() = %v\n", NewBst(4).SortedData())

	tree := NewBst(2)
	tree.Insert(1)
	fmt.Printf("NewBst(2), Insert(1): SortedData() = %v\n", tree.SortedData())

	tree = NewBst(2)
	tree.Insert(2)
	fmt.Printf("NewBst(2), Insert(2): SortedData() = %v\n", tree.SortedData())

	tree = NewBst(2)
	for _, v := range []int{1, 3, 6, 7, 5} {
		tree.Insert(v)
	}
	fmt.Printf("NewBst(2), Insert 1, 3, 6, 7, 5: SortedData() = %v\n", tree.SortedData())
}
