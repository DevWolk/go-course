package main

import (
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

const (
	countdownStart = 3
	finalWord      = "Go!"
)

// Sleeper pauses the countdown between two lines.
type Sleeper interface {
	Sleep()
}

// Countdown writes 3, 2, 1 and Go! to out, one per line, and calls
// sleeper.Sleep between two lines.
func Countdown(out io.Writer, sleeper Sleeper) {
	for i := countdownStart; i > 0; i-- {
		fmt.Fprintln(out, i)
		sleeper.Sleep()
	}

	fmt.Fprintln(out, finalWord)
}

// ConfigurableSleeper sleeps for duration by calling sleep, which is
// time.Sleep in the program and a spy in a test.
type ConfigurableSleeper struct {
	duration time.Duration
	sleep    func(time.Duration)
}

// Sleep pauses for the configured duration.
func (c *ConfigurableSleeper) Sleep() {
	c.sleep(c.duration)
}

// The names of the calls that spyCountdownOperations records.
const (
	write = "write"
	sleep = "sleep"
)

// spyCountdownOperations is both an io.Writer and a Sleeper. It records each
// call in Calls, in the order they happen.
type spyCountdownOperations struct {
	Calls []string
}

// Sleep records a sleep.
func (s *spyCountdownOperations) Sleep() {
	// TODO: record the call
}

// Write records a write and reports that all of p was written.
func (s *spyCountdownOperations) Write(p []byte) (int, error) {
	// TODO: record the call
	return len(p), nil
}

// testCountdown is the body of a test for countdown, a function that should
// behave like Countdown. TestCountdown in main_test.go runs it with
// Countdown; checker_test.go runs it with broken versions.
func testCountdown(t testing.TB, countdown func(io.Writer, Sleeper)) {
	// TODO: check what countdown writes, and that it sleeps between the
	// lines and nowhere else.
}

func main() {
	Countdown(os.Stdout, &ConfigurableSleeper{duration: time.Second, sleep: time.Sleep})
}
