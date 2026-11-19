package main

import "fmt"

// main rolls a few games from the tests and prints their scores.
func main() {
	for _, rolls := range [][]int{
		{3, 6, 3, 6, 3, 6, 3, 6, 3, 6, 3, 6, 3, 6, 3, 6, 3, 6, 3, 6},
		{6, 4, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{10, 5, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10},
		{0, 0},
	} {
		g := NewGame()
		for _, pins := range rolls {
			if err := g.Roll(pins); err != nil {
				fmt.Printf("Roll(%d) = %v\n", pins, err)
				break
			}
		}
		score, err := g.Score()
		fmt.Printf("after %v: Score() = %d, %v\n", rolls, score, err)
	}
	fmt.Println("NewGame().Roll(11) =", NewGame().Roll(11))
}
