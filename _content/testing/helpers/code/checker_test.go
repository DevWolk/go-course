package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReadTestdata(t *testing.T) {
	t.Run("file exists", func(t *testing.T) {
		var got string

		r := record(func(tb testing.TB) { got = readTestdata(tb, "warn.log") })
		if r.done(t) {
			return
		}

		if r.failed {
			t.Fatalf("readTestdata(t, %q) reported a failure: %q", "warn.log", r.msgs)
		}

		if want := "WARN disk almost full\n"; got != want {
			t.Errorf("readTestdata(t, %q) = %q, want %q. Read the file with os.ReadFile(filepath.Join(\"testdata\", name)).",
				"warn.log", got, want)
		}
	})

	t.Run("file is missing", func(t *testing.T) {
		r := record(func(tb testing.TB) { readTestdata(tb, "missing.log") })
		if r.done(t) {
			return
		}

		if !r.failed {
			t.Fatalf("readTestdata(t, %q) reported no failure; it should stop the test when the file cannot be read", "missing.log")
		}

		if !r.stopped {
			t.Errorf("readTestdata(t, %q) reported the failure and returned. "+
				"Use t.Fatal or t.Fatalf: a test cannot go on without its input.", "missing.log")
		}

		if !r.helperFirst {
			t.Errorf("readTestdata did not call t.Helper() before reporting the failure. " +
				"Call it first, so the failure points at the line that called readTestdata.")
		}

		if !r.mentions("missing.log") {
			t.Errorf("readTestdata(t, %q) failed with %q; the message should include the error from os.ReadFile, "+
				"which names the file", "missing.log", r.msgs)
		}
	})
}

// TestYourTestCatchesBugs runs testParseEntry with broken versions of
// ParseEntry. For each of them, your test has to report a failure.
func TestYourTestCatchesBugs(t *testing.T) {
	bugs := []struct {
		name  string // what the broken version does
		parse func(string) (Entry, error)
		want  []string // text your messages have to contain
		hint  string
	}{
		{
			name:  "returns an error for every line",
			parse: func(string) (Entry, error) { return Entry{}, errors.New("broken parser") },
			want:  []string{"broken parser"},
			hint:  "include the error in the message, and stop with t.Fatalf: there is no Entry to check",
		},
		{
			name:  "gets both the level and the message wrong",
			parse: func(string) (Entry, error) { return Entry{Level: "WARNING", Msg: "disk full"}, nil },
			want:  []string{"WARNING", "disk full"},
			hint: "show every wrong field in one run: report each field with t.Errorf and keep going, " +
				"or compare the whole Entry and print it with %+v",
		},
		{
			name:  "returns an empty Entry and no error",
			parse: func(string) (Entry, error) { return Entry{}, nil },
			hint:  "compare the level and the message with the values you want",
		},
	}

	for _, bug := range bugs {
		t.Run(bug.name, func(t *testing.T) {
			r := record(func(tb testing.TB) { testParseEntry(tb, bug.parse) })
			if r.done(t) {
				return
			}

			if !r.failed {
				t.Fatalf("your test passes for a ParseEntry that %s; it should fail. Hint: %s.", bug.name, bug.hint)
			}

			for _, w := range bug.want {
				if !r.mentions(w) {
					t.Errorf("for a ParseEntry that %s, your messages %q do not mention %q. Hint: %s.",
						bug.name, r.msgs, w, bug.hint)
				}
			}
		})
	}
}

// TestYourTestReadsTheFile runs testParseEntry in a directory without
// testdata/warn.log.
func TestYourTestReadsTheFile(t *testing.T) {
	t.Chdir(t.TempDir())

	var lines []string // lines that testParseEntry passed to parse

	r := record(func(tb testing.TB) {
		testParseEntry(tb, func(line string) (Entry, error) {
			lines = append(lines, line)

			return ParseEntry(line)
		})
	})
	if r.done(t) {
		return
	}

	switch {
	case len(lines) > 0:
		t.Errorf("without testdata/warn.log, testParseEntry still called parse with %q. "+
			"Get the line from readTestdata(t, %q), which stops the test when the file is missing.", lines[0], "warn.log")
	case !r.stopped || !r.helper:
		t.Errorf("without testdata/warn.log, testParseEntry was not stopped by your helper. "+
			"Read the file with readTestdata(t, %q).", "warn.log")
	}
}

// recorder stands in for *testing.T when the checker runs your code. It
// records what your code reports instead of failing the real test.
type recorder struct {
	testing.TB // left nil: methods not defined below are not supported

	helper      bool // Helper was called
	helperFirst bool // Helper was called before the first failure
	failed      bool
	stopped     bool     // FailNow, Fatal or Fatalf ended the call
	msgs        []string // from Error, Errorf, Fatal and Fatalf
	panic       any      // a panic that ended the call
	timedOut    bool
}

func (r *recorder) Helper()             { r.helper = true }
func (r *recorder) Name() string        { return "recorder" }
func (r *recorder) Log(...any)          {}
func (r *recorder) Logf(string, ...any) {}
func (r *recorder) Failed() bool        { return r.failed }
func (r *recorder) Fail()               { r.fail() }
func (r *recorder) FailNow()            { r.fail(); r.stop() }
func (r *recorder) Error(args ...any)   { r.report(fmt.Sprint(args...)) }
func (r *recorder) Fatal(args ...any)   { r.report(fmt.Sprint(args...)); r.stop() }

func (r *recorder) Errorf(format string, args ...any) { r.report(fmt.Sprintf(format, args...)) }
func (r *recorder) Fatalf(format string, args ...any) {
	r.report(fmt.Sprintf(format, args...))
	r.stop()
}

func (r *recorder) fail() {
	if !r.failed {
		r.helperFirst = r.helper
	}

	r.failed = true
}

func (r *recorder) report(msg string) {
	r.fail()
	r.msgs = append(r.msgs, msg)
}

func (r *recorder) stop() {
	r.stopped = true
	runtime.Goexit()
}

func (r *recorder) mentions(s string) bool {
	for _, m := range r.msgs {
		if strings.Contains(m, s) {
			return true
		}
	}

	return false
}

// done fails t and reports true when the call did not end normally: it
// timed out or panicked.
func (r *recorder) done(t *testing.T) bool {
	t.Helper()

	switch {
	case r.timedOut:
		t.Fatal("your code did not return within 10 seconds")
	case r.panic != nil:
		if err, ok := r.panic.(runtime.Error); ok && strings.Contains(err.Error(), "nil pointer dereference") {
			t.Fatalf("your code panicked: %v. It may have called a testing.TB method that the checker does not support; "+
				"use Helper, Errorf, Error, Fatalf, Fatal, Logf or Log", r.panic)
		}

		t.Fatalf("your code panicked: %v", r.panic)
	default:
		return false
	}

	return true
}

// record runs f with a recorder in a new goroutine, as the testing package
// runs a test, so that Fatal can end it with runtime.Goexit.
func record(f func(testing.TB)) *recorder {
	r := &recorder{}
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer func() { r.panic = recover() }()

		f(r)
	}()

	select {
	case <-done:
		return r
	case <-time.After(10 * time.Second):
		return &recorder{timedOut: true}
	}
}
