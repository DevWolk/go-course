package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, game := range [][2][]string{
		{{"2"}, {"3"}},
		{{"2", "4"}, {"3", "5", "6"}},
		{{"2", "A"}, {"3", "4", "5", "6", "7"}},
		{{"2", "A", "7", "8", "Q"}, {"3", "4", "5", "6", "K"}},
		{{"J", "2", "3"}, {"4", "J", "5"}},
	} {
		fmt.Printf("SimulateGame(%q, %q) = %+v\n", game[0], game[1], SimulateGame(game[0], game[1]))
	}
}
