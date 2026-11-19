package main

import (
	"fmt"
	"io"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestYourTestCatchesBugs runs testCountdown with broken versions of
// Countdown. For each of them, your test has to report a failure.
func TestYourTestCatchesBugs(t *testing.T) {
	bugs := []struct {
		name      string // what the broken version does
		countdown func(io.Writer, Sleeper)
		hint      string
	}{
		{
			name:      "writes all numbers on one line",
			countdown: oneLine,
			hint:      `compare everything it writes with "3\n2\n1\nGo!\n"`,
		},
		{
			name:      "never sleeps",
			countdown: neverSleeps,
			hint:      "pass a spy as the sleeper and check the calls it recorded",
		},
		{
			name:      "sleeps once more after Go!",
			countdown: sleepsAfterGo,
			hint:      "compare the whole list of calls with the list you want, not only its start",
		},
		{
			name:      "sleeps three times before it writes anything",
			countdown: sleepsFirst,
			hint:      "pass one spy as both the writer and the sleeper, so it records writes and sleeps in one list",
		},
		{
			name:      "sleeps before each number instead of after it",
			countdown: sleepsBeforeEachNumber,
			hint:      "pass one spy as both the writer and the sleeper, and check the order of the calls",
		},
	}

	for _, bug := range bugs {
		t.Run(bug.name, func(t *testing.T) {
			r := record(func(tb testing.TB) { testCountdown(tb, bug.countdown) })

			switch {
			case r == nil:
				t.Fatal("testCountdown did not return within 10 seconds")
			case r.unsupported != "":
				t.Fatal(r.unsupported)
			case !r.failed:
				t.Errorf("your test passes for a Countdown that %s; it should fail. Hint: %s.", bug.name, bug.hint)
			case r.panic == nil && len(r.msgs) == 0:
				t.Errorf("your test fails for a Countdown that %s, but prints no message. "+
					"Report the failure with t.Errorf and say what was wrong.", bug.name)
			}
		})
	}
}

func oneLine(out io.Writer, sleeper Sleeper) {
	for i := countdownStart; i > 0; i-- {
		fmt.Fprint(out, i, " ")
		sleeper.Sleep()
	}

	fmt.Fprintln(out, finalWord)
}

func neverSleeps(out io.Writer, _ Sleeper) {
	for i := countdownStart; i > 0; i-- {
		fmt.Fprintln(out, i)
	}

	fmt.Fprintln(out, finalWord)
}

func sleepsAfterGo(out io.Writer, sleeper Sleeper) {
	Countdown(out, sleeper)
	sleeper.Sleep()
}

func sleepsFirst(out io.Writer, sleeper Sleeper) {
	for range countdownStart {
		sleeper.Sleep()
	}

	neverSleeps(out, sleeper)
}

func sleepsBeforeEachNumber(out io.Writer, sleeper Sleeper) {
	for i := countdownStart; i > 0; i-- {
		sleeper.Sleep()
		fmt.Fprintln(out, i)
	}

	fmt.Fprintln(out, finalWord)
}

// recorder stands in for *testing.T when the checker runs your code. It
// records what your code reports instead of failing the real test.
type recorder struct {
	testing.TB // left nil: methods not defined below are not supported

	failed      bool
	msgs        []string // from Error, Errorf, Fatal and Fatalf
	panic       any      // a panic that ended the call
	unsupported string   // set when your code called a method the recorder lacks
}

func (r *recorder) Helper()                   {}
func (r *recorder) Name() string              { return "recorder" }
func (r *recorder) Log(...any)                {}
func (r *recorder) Logf(string, ...any)       {}
func (r *recorder) Fail()                     { r.failed = true }
func (r *recorder) Failed() bool              { return r.failed }
func (r *recorder) FailNow()                  { r.failed = true; runtime.Goexit() }
func (r *recorder) Error(args ...any)         { r.report(fmt.Sprint(args...)) }
func (r *recorder) Fatal(args ...any)         { r.report(fmt.Sprint(args...)); runtime.Goexit() }
func (r *recorder) Errorf(f string, a ...any) { r.report(fmt.Sprintf(f, a...)) }
func (r *recorder) Fatalf(f string, a ...any) { r.report(fmt.Sprintf(f, a...)); runtime.Goexit() }

func (r *recorder) report(msg string) {
	r.failed = true
	r.msgs = append(r.msgs, msg)
}

// record runs f with a recorder in a new goroutine, as the testing package
// runs a test, so that Fatal can end it with runtime.Goexit. It returns nil
// when f does not return within 10 seconds.
func record(f func(testing.TB)) *recorder {
	r := &recorder{}
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer func() {
			p := recover()
			if p == nil {
				return
			}

			if err, ok := p.(runtime.Error); ok && strings.Contains(err.Error(), "nil pointer dereference") {
				r.unsupported = "your test called a testing.TB method that the checker does not support; " +
					"use Errorf, Error, Fatalf, Fatal, Logf or Log"

				return
			}

			r.failed = true
			r.panic = p
		}()

		f(r)
	}()

	select {
	case <-done:
		return r
	case <-time.After(10 * time.Second):
		return nil
	}
}
