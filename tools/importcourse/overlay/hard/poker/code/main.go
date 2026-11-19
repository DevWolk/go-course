package main

import "fmt"

// main picks the best hands in a few deals from the tests.
func main() {
	for _, hands := range [][]string{
		{"4♢ 5♤ 6♤ 8♢ 3♧", "2♤ 4♧ 7♤ 9♡ 10♡", "3♤ 4♤ 5♢ 6♡ J♡"},
		{"4♢ 5♤ 6♤ 8♢ 3♧", "2♤ 4♧ 7♤ 9♡ 10♡", "3♤ 4♤ 5♢ 6♡ J♡", "3♡ 4♡ 5♧ 6♧ J♢"},
		{"4♤ 5♡ 6♧ 8♢ K♡", "2♤ 4♡ 6♤ 4♢ J♡"},
		{"4♤ 5♡ 4♧ 8♢ 4♡", "4♢ A♡ 3♤ 2♢ 5♧"},
		{"3♡ 6♡ 7♡ 8♡ 5♡", "4♤ 5♡ 4♧ 5♢ 4♡"},
		{"1♢ 2♡ 3♡ 4♡ 5♡"},
		{"2♡ 3♡ 4♡ 5♡"},
	} {
		best, err := BestHand(hands)
		fmt.Printf("BestHand(%q) = %q, %v\n", hands, best, err)
	}
}
