package course_test

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/runner"
	"github.com/DevWolk/go-course/tools/lessonfix/fix"
)

var lessons = flag.Bool("lessons", false, "build and run every lesson")

// TestLessons checks the course as a learner meets it: every example behaves
// as its lesson says, every exercise's tests build with its starting code and
// fail (or pass, when the lesson is about refactoring it), and pass with its
// solution.
func TestLessons(t *testing.T) {
	t.Parallel()

	if !*lessons {
		t.Skip("run with -lessons")
	}

	c, err := content.Load(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	r := runner.Runner{Timeout: 2 * time.Minute}

	for _, l := range c.Lessons() {
		if !l.HasCode() {
			continue
		}

		t.Run(l.ID, func(t *testing.T) {
			t.Parallel()

			switch l.Kind {
			case content.KindExample:
				checkExample(t, r, l)
			case content.KindExercise:
				checkExercise(t, r, l)
			case content.KindText:
			}
		})
	}
}

func checkExample(t *testing.T, r runner.Runner, l *content.Lesson) {
	t.Helper()

	checkStart(t, r, l, materialize(t, l, false))
}

// checkStart checks the lesson's code as the learner first gets it: it fails
// to build when the lesson says so, and otherwise Run ends on its own with
// the exit status the lesson declares.
func checkStart(t *testing.T, r runner.Runner, l *content.Lesson, dir string) {
	t.Helper()

	if l.Expect == content.ExpectBuildError {
		if out, err := goCmd(t, dir, "build", "-o", os.DevNull, "."); err == nil {
			t.Fatalf("expected a build error, but it builds:\n%s", out)
		}

		return
	}

	checkRun(t, r, dir, l.ExitCode, "")
}

// checkRun runs the program in dir and wants it to end with status want.
func checkRun(t *testing.T, r runner.Runner, dir string, want int, what string) {
	t.Helper()

	res, err := r.Run(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	switch {
	case res.BuildFailed:
		t.Fatalf("Run%s: the program does not build:\n%s", what, res.Output)
	case res.TimedOut:
		t.Fatalf("Run%s: the program did not end on its own:\n%s", what, res.Output)
	case res.ExitCode != want:
		t.Fatalf("Run%s: exit status %d, want %d:\n%s", what, res.ExitCode, want, res.Output)
	}
}

func checkExercise(t *testing.T, r runner.Runner, l *content.Lesson) {
	t.Helper()

	start := materialize(t, l, false)
	checkStart(t, r, l, start)
	checkTestsBuild(t, l, start)

	res, err := r.Test(t.Context(), start, l.Race)
	if err != nil {
		t.Fatal(err)
	}

	switch wantPass := l.Expect == content.ExpectTestsPass; {
	case res.Passed && !wantPass:
		t.Fatal("the starting code already passes the tests")
	case !res.Passed && wantPass:
		t.Fatalf("the starting code fails the tests, but the lesson says they pass:\n%s", res.Output)
	}

	dir := materialize(t, l, true)

	if out, err := goCmd(t, dir, "vet", "."); err != nil {
		t.Fatalf("go vet on the solution:\n%s", out)
	}

	if out, err := goCmd(t, dir, "test", "-race", "-count=1", "."); err != nil {
		t.Fatalf("the solution fails its tests:\n%s", out)
	}

	checkRun(t, r, dir, 0, " with the solution")
}

// checkTestsBuild checks that an exercise's tests build with its starting
// code, so that Check reports each test, unless the lesson says that the
// learner first declares the names they use.
func checkTestsBuild(t *testing.T, l *content.Lesson, dir string) {
	t.Helper()

	if l.Expect == content.ExpectBuildError {
		return
	}

	out, err := goCmd(t, dir, "test", "-count=1", "-run", "^$", ".")

	switch {
	case err != nil && l.Expect != content.ExpectTestsBuildError:
		t.Fatalf("the tests do not build with the starting code:\n%s", out)
	case err == nil && l.Expect == content.ExpectTestsBuildError:
		t.Fatal("expected the tests not to build with the starting code, but they do")
	}
}

// materialize writes the lesson as a learner's workspace would hold it,
// optionally with the solution applied.
func materialize(t *testing.T, l *content.Lesson, solved bool) string {
	t.Helper()

	dir := t.TempDir()
	write := func(name string, data []byte) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write("go.mod", []byte(workspace.GoMod()))

	for _, f := range l.Files {
		write(f.Name, f.Data)
	}

	if solved {
		for _, f := range l.Solution {
			write(f.Name, f.Data)
		}
	}

	return dir
}

func goCmd(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "go", args...) //nolint:gosec // G204: the go command on a lesson copy
	cmd.Dir = dir

	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off", "GOENV=off", "GOFLAGS=", "CGO_ENABLED=1") // -race needs cgo
	out, err := cmd.CombinedOutput()

	return strings.TrimSpace(string(out)), err
}

// TestLessonsModern checks that go fix has nothing to change in the lessons,
// apart from those that keep an older form on purpose.
func TestLessonsModern(t *testing.T) {
	t.Parallel()

	if !*lessons {
		t.Skip("run with -lessons")
	}

	c, err := content.Load(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	keep, err := fix.Keep()
	if err != nil {
		t.Fatal(err)
	}

	chapters := map[string]bool{}
	for _, ch := range c.Chapters {
		chapters[ch.Slug+"/*"] = true
	}

	for key, reason := range keep {
		if _, err := c.Lesson(key); err != nil && !chapters[key] {
			t.Errorf("keep.json: %s is not a lesson or a chapter", key)
		}

		if reason == "" {
			t.Errorf("keep.json: %s has no reason", key)
		}
	}

	for _, l := range c.Lessons() {
		if fix.Kept(keep, l) {
			continue
		}

		t.Run(l.ID, func(t *testing.T) {
			t.Parallel()

			changes, err := fix.Lesson(t.Context(), l)
			if err != nil {
				t.Fatal(err)
			}

			for _, ch := range changes {
				t.Errorf("go fix changes %s (solution: %v); run make lessonfix or list the lesson in tools/lessonfix/fix/keep.json with the reason", ch.Name, ch.Solution)
			}
		})
	}
}
