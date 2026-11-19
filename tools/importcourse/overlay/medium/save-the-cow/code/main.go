package main

import "fmt"

// main plays one game from the tests and prints the game after each guess.
func main() {
	g := NewGame("loot")
	fmt.Printf("NewGame(%q): MaskedWord() = %q, RemainingGuesses() = %d, State() = %q\n",
		"loot", g.MaskedWord(), g.RemainingGuesses(), g.State())

	for _, r := range []rune{'t', 't', 'o', 'l'} {
		err := g.Guess(r)
		fmt.Printf("Guess(%q) = %v: MaskedWord() = %q, RemainingGuesses() = %d, State() = %q\n",
			r, err, g.MaskedWord(), g.RemainingGuesses(), g.State())
	}

	fmt.Printf("Guess('x') = %v\n", g.Guess('x'))
}
