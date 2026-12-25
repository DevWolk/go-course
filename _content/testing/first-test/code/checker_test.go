package main

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestYourTestCatchesBugs runs testReverse with broken versions of Reverse.
// For each of them, your test has to report a failure.
func TestYourTestCatchesBugs(t *testing.T) {
	bugs := []struct {
		name    string // what the broken version does
		reverse func(string) string
		hint    string
	}{
		{
			name:    "returns its input unchanged",
			reverse: func(s string) string { return s },
			hint:    `check a string with a few different letters, such as "abcd"`,
		},
		{
			name:    "swaps only the first and the last character",
			reverse: swapEnds,
			hint:    `check a string of four or more characters, such as "abcd"`,
		},
		{
			name:    "reverses bytes, not characters",
			reverse: reverseBytes,
			hint:    `check a string with a non-ASCII letter, such as "héllo"`,
		},
		{
			name:    "panics on the empty string",
			reverse: panicOnEmpty,
			hint:    `check the empty string, ""`,
		},
	}

	for _, bug := range bugs {
		t.Run(bug.name, func(t *testing.T) {
			var wrong []call // calls of the broken Reverse that returned a wrong result

			reverse := func(s string) string {
				got := bug.reverse(s)
				if want := reversed(s); got != want {
					wrong = append(wrong, call{in: s, got: got, want: want})
				}

				return got
			}

			r := record(func(tb testing.TB) { testReverse(tb, reverse) })

			switch {
			case r == nil:
				t.Fatal("testReverse did not return within 10 seconds")
			case r.unsupported != "":
				t.Fatal(r.unsupported)
			case !r.failed:
				t.Errorf("your test passes for a Reverse that %s; it should fail. Hint: %s.", bug.name, bug.hint)
			case r.panic == nil && len(r.msgs) == 0:
				t.Errorf("your test fails for a Reverse that %s, but prints no message. "+
					"Report the failure with t.Errorf and say what was wrong.", bug.name)
			case r.panic == nil && !r.describes(wrong):
				t.Errorf("your test fails for a Reverse that %s with the message %q. "+
					"A message should contain the input, the result and the value you want, for example: "+
					`Reverse("abcd") = "dbca", want "dcba"`, bug.name, r.msgs[0])
			}
		})
	}
}

// call is one call of a broken Reverse and the result a correct one returns.
type call struct{ in, got, want string }

// reversed is a correct Reverse that does not depend on your main.go.
func reversed(s string) string {
	r := []rune(s)
	slices.Reverse(r)

	return string(r)
}

func swapEnds(s string) string {
	r := []rune(s)
	if len(r) > 1 {
		r[0], r[len(r)-1] = r[len(r)-1], r[0]
	}

	return string(r)
}

func reverseBytes(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}

	return string(b)
}

func panicOnEmpty(s string) string {
	r := []rune(s)
	last := r[len(r)-1] // index out of range for ""

	return string(last) + Reverse(string(r[:len(r)-1]))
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

// describes reports whether a message contains the input, the result and the
// wanted value of one of the calls.
func (r *recorder) describes(calls []call) bool {
	for _, m := range r.msgs {
		for _, c := range calls {
			if contains(m, c.in) && contains(m, c.got) && contains(m, c.want) {
				return true
			}
		}
	}

	return false
}

// contains reports whether msg contains s as %s, %q or %+q prints it.
func contains(msg, s string) bool {
	return strings.Contains(msg, s) ||
		strings.Contains(msg, strconv.Quote(s)) ||
		strings.Contains(msg, strconv.QuoteToASCII(s))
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
