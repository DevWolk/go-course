package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	oldText = "total  12.50 km\n"
	newText = "total  13.75 km\n"
)

var goldenFile = filepath.Join("testdata", "sum.golden")

func TestGoldenCompares(t *testing.T) {
	t.Run("same text", func(t *testing.T) {
		inDirWith(t, oldText)

		r := record(t, func(tb testing.TB) { golden(tb, "sum", oldText, false) })

		if r.failed {
			t.Errorf("golden failed with %q although the file holds the same text", r.msgs)
		}
	})

	t.Run("other text", func(t *testing.T) {
		inDirWith(t, oldText)

		r := record(t, func(tb testing.TB) { golden(tb, "sum", newText, false) })

		if !r.failed {
			t.Fatalf("golden did not fail for the text %q although %s holds %q", newText, goldenFile, oldText)
		}

		if !r.helperFirst {
			t.Error("golden did not call t.Helper() before it reported the failure, " +
				"so the failure points into golden and not at the test that called it")
		}

		if !r.mentions(newText) || !r.mentions(oldText) {
			t.Errorf("golden failed with %q; the message should contain both the text it got, %q, and the text in the file, %q",
				r.msgs, newText, oldText)
		}

		if !r.mentions("-update") {
			t.Errorf("golden failed with %q; the message should say that go test -update accepts the new text", r.msgs)
		}

		if data := readGolden(t); data != oldText {
			t.Errorf("golden changed %s to %q; without update it must only read the file", goldenFile, data)
		}
	})

	t.Run("only the last newline differs", func(t *testing.T) {
		inDirWith(t, newText+"\n")

		if r := record(t, func(tb testing.TB) { golden(tb, "sum", newText, false) }); !r.failed {
			t.Errorf("golden did not fail for the text %q although %s holds %q", newText, goldenFile, newText+"\n")
		}
	})

	t.Run("no file", func(t *testing.T) {
		t.Chdir(t.TempDir())

		if err := os.Mkdir("testdata", 0o700); err != nil {
			t.Fatal(err)
		}

		r := record(t, func(tb testing.TB) { golden(tb, "sum", newText, false) })

		if !r.stopped {
			t.Errorf("golden did not stop the test although %s does not exist. Use t.Fatal or t.Fatalf: "+
				"there is nothing to compare with.", goldenFile)
		} else if _, err := os.ReadFile(goldenFile); err != nil && !r.mentions(err.Error()) {
			t.Errorf("golden failed with %q; the message should include the error from os.ReadFile, %q", r.msgs, err)
		}

		if _, err := os.Stat(goldenFile); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("golden created %s without update. A test whose file is missing would then always pass.", goldenFile)
		}
	})
}

func TestGoldenUpdates(t *testing.T) {
	t.Run("other text", func(t *testing.T) {
		inDirWith(t, oldText)
		checkUpdate(t)
	})

	t.Run("no testdata directory", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkUpdate(t)
	})
}

// checkUpdate calls golden with update set and checks the file it wrote.
func checkUpdate(t *testing.T) {
	t.Helper()

	r := record(t, func(tb testing.TB) { golden(tb, "sum", newText, true) })

	if r.failed {
		t.Fatalf("golden with update set failed with %q; it should write %s and let the test pass. "+
			"Create the directory with os.MkdirAll first.", r.msgs, goldenFile)
	}

	if data := readGolden(t); data != newText {
		t.Errorf("after golden with update set, %s holds %q, want %q", goldenFile, data, newText)
	}
}

// inDirWith makes a new directory the current one until the test ends. Its
// golden file holds text.
func inDirWith(t *testing.T, text string) {
	t.Helper()
	t.Chdir(t.TempDir())

	if err := os.Mkdir("testdata", 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(goldenFile, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readGolden(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatalf("the golden file is not there: %v", err)
	}

	return string(data)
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

// mentions reports whether a message contains s as %s or %q prints it.
func (r *recorder) mentions(s string) bool {
	for _, m := range r.msgs {
		if strings.Contains(m, strings.TrimSpace(s)) || strings.Contains(m, strconv.Quote(s)) {
			return true
		}
	}

	return false
}

// record runs f with a recorder in a new goroutine, as the testing package
// runs a test, so that Fatal can end it with runtime.Goexit.
func record(t *testing.T, f func(testing.TB)) *recorder {
	t.Helper()

	r := &recorder{}
	done := make(chan any, 1)

	go func() {
		defer func() { done <- recover() }()

		f(r)
	}()

	select {
	case p := <-done:
		if p != nil {
			t.Fatalf("golden panicked: %v. If this is a nil pointer dereference, it may have called a testing.TB method "+
				"that the checker does not support; use Helper, Errorf, Error, Fatalf, Fatal, Logf or Log.", p)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("golden did not return within 10 seconds")
	}

	return r
}
