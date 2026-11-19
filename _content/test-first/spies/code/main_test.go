package main

import (
	"testing"
	"time"
)

// TestCountdown is the test you would normally write in this file. Its body
// is testCountdown in main.go.
func TestCountdown(t *testing.T) {
	testCountdown(t, Countdown)
}

// spyTime records the duration it was asked to sleep, without sleeping.
type spyTime struct {
	slept time.Duration
}

func (s *spyTime) Sleep(d time.Duration) { s.slept = d }

func TestConfigurableSleeper(t *testing.T) {
	spy := &spyTime{}
	sleeper := &ConfigurableSleeper{duration: 5 * time.Second, sleep: spy.Sleep}

	sleeper.Sleep()

	if spy.slept != 5*time.Second {
		t.Errorf("ConfigurableSleeper{duration: 5s}.Sleep() slept %v, want 5s", spy.slept)
	}
}
