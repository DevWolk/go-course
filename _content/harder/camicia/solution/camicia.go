package main

import (
	"strconv"
	"strings"
)

// Outcome is how a game ends: whether it finishes, and how many cards were
// played and tricks taken until it finished or started to loop.
type Outcome struct {
	finishes bool
	cards    int
	tricks   int
}

// penalty is what each payment card makes the opponent pay.
var penalty = map[string]int{"A": 4, "K": 3, "Q": 2, "J": 1}

// SimulateGame plays the game from the two decks, top card first.
func SimulateGame(playerA, playerB []string) Outcome {
	hands := [2][]string{normalize(playerA), normalize(playerB)}
	seen := map[string]bool{}
	player := 0

	var out Outcome

	for {
		// A round starts with an empty pile. The game is deterministic, so
		// meeting the same decks and player again means it never ends.
		key := strings.Join(hands[0], "") + "|" + strings.Join(hands[1], "") + "|" + strconv.Itoa(player)
		if seen[key] {
			return out
		}

		seen[key] = true
		player = playRound(&hands, player, &out)

		if len(hands[0]) == 0 || len(hands[1]) == 0 {
			out.finishes = true
			return out
		}
	}
}

// playRound plays from player's turn until someone collects the pile, and
// returns that player, who starts the next round.
func playRound(hands *[2][]string, player int, out *Outcome) int {
	var pile []string

	due, owner := 0, -1 // the penalty player pays, and who placed the payment card

	collect := func(winner int) int {
		hands[winner] = append(hands[winner], pile...)
		out.tricks++

		return winner
	}

	for {
		if len(hands[player]) == 0 {
			return collect(1 - player)
		}

		card := hands[player][0]
		hands[player] = hands[player][1:]
		pile = append(pile, card)
		out.cards++

		switch p, ok := penalty[card]; {
		case ok:
			owner, due = player, p
			player = 1 - player
		case due == 0:
			player = 1 - player
		default:
			if due--; due == 0 {
				return collect(owner)
			}
		}
	}
}

// normalize keeps the payment cards and turns number cards into "-": their
// values do not matter.
func normalize(cards []string) []string {
	hand := make([]string, len(cards))
	for i, card := range cards {
		if _, ok := penalty[card]; ok {
			hand[i] = card
		} else {
			hand[i] = "-"
		}
	}

	return hand
}
