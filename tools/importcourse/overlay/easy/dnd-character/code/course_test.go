package main

import "testing"

// The tests in this file check that the scores follow the rules for the dice;
// Exercism's tests check only that they are between 3 and 18.

// The average is far enough from the limits that a correct Ability does not
// fail by chance.
func TestAbilityAverage(t *testing.T) {
	const calls = 20000
	sum := 0
	for range calls {
		sum += Ability()
	}
	if average := float64(sum) / calls; average < 12 || average > 12.5 {
		t.Errorf("the average of %d calls of Ability() is %.2f, want about 12.24: roll four dice and add the largest three", calls, average)
	}
}

func TestAbilityIsRandom(t *testing.T) {
	first := Ability()
	for range 1000 {
		if Ability() != first {
			return
		}
	}
	t.Errorf("Ability() returned %d every time, want random scores", first)
}

func TestAbilitiesAreRolledSeparately(t *testing.T) {
	for range 1000 {
		c := GenerateCharacter()
		for _, score := range []int{c.Dexterity, c.Constitution, c.Intelligence, c.Wisdom, c.Charisma} {
			if score != c.Strength {
				return
			}
		}
	}
	t.Error("the six abilities of a character always have the same score, want a separate throw for each")
}
