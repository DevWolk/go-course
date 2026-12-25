package main

import "errors"

var (
	ErrNegativeRollIsInvalid        = errors.New("Negative roll is invalid")
	ErrPinCountExceedsPinsOnTheLane = errors.New("Pin count exceeds pins on the lane")
	ErrPrematureScore               = errors.New("Score cannot be taken until the end of the game")
	ErrCannotRollAfterGameOver      = errors.New("Cannot roll after game is over")
)

const (
	pinsPerFrame      = 10
	framesPerGame     = 10
	maxRollsPerFrame  = 2
	maxRollsLastFrame = 3
	maxRolls          = (maxRollsPerFrame * (framesPerGame - 1)) + maxRollsLastFrame
)

// Game records the data to track a game's progress.
type Game struct {
	rolls       [maxRolls]int // storage for the rolls
	nRolls      int           // counts the rolls accumulated.
	nFrames     int           // counts completed frames, up to framesPerGame.
	rFrameStart int           // tracks the starting roll of each frame.
}

// NewGame returns a fresh zero-valued game struct.
func NewGame() *Game {
	return &Game{}
}

// Roll records one roll for a bowling frame with 'pins' knocked down.
// An error is possible depending on pin value and previous rolls; such a roll
// is not recorded.
func (g *Game) Roll(pins int) error {
	// Validate the roll before recording it.
	if pins < 0 {
		return ErrNegativeRollIsInvalid
	}
	if g.completedFrames() == framesPerGame {
		return ErrCannotRollAfterGameOver
	}
	if pins > g.standingPins() {
		return ErrPinCountExceedsPinsOnTheLane
	}
	// Record the roll.
	g.rolls[g.nRolls] = pins
	g.nRolls++

	if g.completedFrames() < framesPerGame-1 {
		// Frames before the last one end with a strike or the second roll.
		if pins == pinsPerFrame || g.rollsThisFrame() == maxRollsPerFrame {
			g.completeTheFrame()
		}
		return nil
	}
	// The last frame has a third roll after a strike or a spare.
	switch g.rollsThisFrame() {
	case maxRollsPerFrame:
		if g.rawFrameScore(g.rFrameStart) < pinsPerFrame {
			g.completeTheFrame()
		}
	case maxRollsLastFrame:
		g.completeTheFrame()
	}
	return nil
}

// standingPins returns the number of pins the next roll can knock down.
func (g *Game) standingPins() int {
	standing := pinsPerFrame
	for _, pins := range g.rolls[g.rFrameStart:g.nRolls] {
		standing -= pins
		if standing == 0 {
			// Only in the last frame: the pins are set up again for a fill ball.
			standing = pinsPerFrame
		}
	}
	return standing
}

// Score returns the score of the game with a potential error.
func (g *Game) Score() (int, error) {
	if g.completedFrames() != framesPerGame {
		return 0, ErrPrematureScore
	}

	score := 0
	frameStart := 0

	for range framesPerGame {
		switch {
		case g.isStrike(frameStart):
			score += pinsPerFrame + g.strikeBonus(frameStart)
			frameStart++
		case g.isSpare(frameStart):
			score += pinsPerFrame + g.spareBonus(frameStart)
			frameStart += maxRollsPerFrame
		default:
			score += g.rawFrameScore(frameStart)
			frameStart += maxRollsPerFrame
		}
	}
	return score, nil
}

func (g *Game) rollsThisFrame() int     { return g.nRolls - g.rFrameStart }
func (g *Game) completeTheFrame()       { g.nFrames++; g.rFrameStart = g.nRolls }
func (g *Game) completedFrames() int    { return g.nFrames }
func (g *Game) isStrike(f int) bool     { return g.rolls[f] == pinsPerFrame }
func (g *Game) rawFrameScore(f int) int { return g.rolls[f] + g.rolls[f+1] }
func (g *Game) spareBonus(f int) int    { return g.rolls[f+2] }
func (g *Game) strikeBonus(f int) int   { return g.rolls[f+1] + g.rolls[f+2] }
func (g *Game) isSpare(f int) bool      { return (g.rolls[f] + g.rolls[f+1]) == pinsPerFrame }
