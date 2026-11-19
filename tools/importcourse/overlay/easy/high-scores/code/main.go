package main

import "fmt"

// main calls the exercise's constructor and methods on scores from its tests.
func main() {
	for _, scores := range [][]int{
		{10, 30, 90, 30, 100, 20, 10, 0, 30, 40, 40, 70, 70},
		{30, 70},
	} {
		h := NewHighScores(scores)
		fmt.Printf("h := NewHighScores(%v)\n", scores)
		fmt.Printf("h.Scores() = %v\n", h.Scores())
		fmt.Printf("h.Latest() = %d\n", h.Latest())
		fmt.Printf("h.PersonalBest() = %d\n", h.PersonalBest())
		fmt.Printf("h.TopThree() = %v\n", h.TopThree())
	}
}
