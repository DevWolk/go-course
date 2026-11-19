package main

import (
	"fmt"

	"lesson/tree"
)

// Walk walks the tree t sending all values
// from the tree to the channel ch.
func Walk(t *tree.Tree, ch chan int) {
	// TODO: send the values of t to ch in order.
}

// Same determines whether the trees
// t1 and t2 contain the same values.
func Same(t1, t2 *tree.Tree) bool {
	return false // TODO: walk both trees and compare their values.
}

func main() {
	fmt.Println(Same(tree.New(1), tree.New(1)), "(want true)")
	fmt.Println(Same(tree.New(1), tree.New(2)), "(want false)")
}
