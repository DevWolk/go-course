package main

import "fmt"

// main spells out a few numbers from the tests.
func main() {
	for _, n := range []int64{0, 14, 22, 123, 1234, 1002345, 987654321123, -1, 1000000000000} {
		words, ok := Say(n)
		fmt.Printf("Say(%d) = %q, %t\n", n, words, ok)
	}
}
