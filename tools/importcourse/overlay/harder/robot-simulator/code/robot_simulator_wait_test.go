package main

import (
	"testing"
	"time"
)

// waitLimit ends the wait for a robot or a room that never answers. Working
// ones answer at once.
const waitLimit = 2 * time.Second

// sendCommand sends c to the robot, or fails the test when nobody takes it.
func sendCommand(t *testing.T, cmd chan<- Command, c Command) {
	t.Helper()
	select {
	case cmd <- c:
	case <-time.After(waitLimit):
		t.Fatalf("StartRobot did not take the command %q within %v", c, waitLimit)
	}
}

// awaitReport returns the room's final report, or fails the test when it does
// not come.
func awaitReport[T any](t *testing.T, rep <-chan T) T {
	t.Helper()
	select {
	case r := <-rep:
		return r
	case <-time.After(waitLimit):
		t.Fatalf("no final report from the room within %v", waitLimit)
		panic("unreachable")
	}
}
