package main

import "testing"

const previousRollErrorMessage = `
	Unexpected error occurred: %v
	while applying the previous rolls for the
	test case: %v
	The error was returned from Roll(%d) for previousRolls[%d].`

func applyPreviousRolls(g *Game, rolls []int) (index, pins int, err error) {
	for index, pins := range rolls {
		if err := g.Roll(pins); err != nil {
			return index, pins, err
		}
	}
	return 0, 0, nil
}

func TestRoll(t *testing.T) {
	for _, tc := range rollTestCases {
		t.Run(tc.description, func(t *testing.T) {
			g := NewGame()
			index, pins, err := applyPreviousRolls(g, tc.previousRolls)
			if err != nil {
				t.Fatalf(previousRollErrorMessage, err, tc.previousRolls, pins, index)
			}
			err = g.Roll(tc.roll)
			if tc.valid && err != nil {
				t.Fatalf("Roll(%d) after Previous Rolls: %#v returned unexpected error: %v", tc.roll, tc.previousRolls, err)
			} else if !tc.valid && err == nil {
				t.Fatalf("Roll(%d) after Previous Rolls: %#v expected an error, got nil\n\tExplanation: %s", tc.roll, tc.previousRolls, tc.explainText)
			}
		})
	}
}

func TestRefusedRollDoesNotCount(t *testing.T) {
	g := NewGame()
	for range 2 {
		if err := g.Roll(5); err != nil {
			t.Fatalf("Roll(5) returned unexpected error: %v", err)
		}
		if err := g.Roll(6); err == nil {
			t.Fatal("Roll(6) after Roll(5) expected an error, got nil")
		}
		if err := g.Roll(3); err != nil {
			t.Fatalf("Roll(3) after Roll(5) and a refused Roll(6) returned unexpected error: %v", err)
		}
	}
	for range 16 {
		if err := g.Roll(0); err != nil {
			t.Fatalf("Roll(0) returned unexpected error: %v", err)
		}
	}
	if score, err := g.Score(); score != 16 || err != nil {
		t.Fatalf("Score() after two frames of 5, 3 with a refused roll in each and then zeros = %d, %v, want: 16, <nil>", score, err)
	}
}

func TestScore(t *testing.T) {
	for _, tc := range scoreTestCases {
		t.Run(tc.description, func(t *testing.T) {
			g := NewGame()
			index, pins, err := applyPreviousRolls(g, tc.previousRolls)
			if err != nil {
				t.Fatalf(previousRollErrorMessage, err, tc.previousRolls, pins, index)
			}
			score, err := g.Score()
			switch {
			case !tc.valid:
				if err == nil {
					t.Fatalf("Score() after Previous Rolls: %#v expected an error, got score %d\n\tExplanation: %s", tc.previousRolls, score, tc.explainText)
				}
			case err != nil:
				t.Fatalf("Score() after Previous Rolls: %#v returned error: %v, want: %d", tc.previousRolls, err, tc.score)
			case score != tc.score:
				t.Fatalf("Score() after Previous Rolls: %#v = %d, want: %d", tc.previousRolls, score, tc.score)
			}
		})
	}
}
