package main

import "fmt"

// main tries to chain a few sets of dominoes from the tests.
func main() {
	for _, dominoes := range [][]Domino{
		{},
		{{1, 1}},
		{{1, 2}},
		{{1, 2}, {3, 1}, {2, 3}},
		{{1, 2}, {1, 3}, {2, 3}},
		{{1, 2}, {4, 1}, {2, 3}},
		{{1, 1}, {2, 2}},
	} {
		call := fmt.Sprintf("MakeChain(%v)", dominoes)
		chain, ok := MakeChain(dominoes)
		fmt.Printf("%s = %v, %t\n", call, chain, ok)
	}
}
