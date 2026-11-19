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
	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/lessonfix"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/workspace"
)

var lessons = flag.Bool("lessons", false, "build and run every lesson")

// TestLessons checks the course as a learner meets it: every example behaves
// as its lesson says, every exercise fails with its starting code and passes
// with its solution.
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

	dir := materialize(t, l, false)

	switch l.Expect {
	case content.ExpectBuildError:
		if out, err := goCmd(t, dir, "build", "-o", os.DevNull, "."); err == nil {
			t.Fatalf("expected a build error, but it builds:\n%s", out)
		}
	case content.ExpectNoRun:
		if out, err := goCmd(t, dir, "vet", "."); err != nil {
			t.Fatalf("go vet:\n%s", out)
		}
	case content.ExpectRuns:
		res, err := r.Run(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}

		if !res.Passed {
			t.Fatalf("run failed (exit %d, timed out %v):\n%s", res.ExitCode, res.TimedOut, res.Output)
		}
	}
}

func checkExercise(t *testing.T, r runner.Runner, l *content.Lesson) {
	t.Helper()

	start, err := r.Test(t.Context(), materialize(t, l, false))
	if err != nil {
		t.Fatal(err)
	}

	if start.Passed {
		t.Fatal("the starting code already passes the tests")
	}

	dir := materialize(t, l, true)

	if out, err := goCmd(t, dir, "vet", "."); err != nil {
		t.Fatalf("go vet on the solution:\n%s", out)
	}

	if out, err := goCmd(t, dir, "test", "-race", "-count=1", "."); err != nil {
		t.Fatalf("the solution fails its tests:\n%s", out)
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

	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=1") // -race needs cgo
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

	keep, err := lessonfix.Keep()
	if err != nil {
		t.Fatal(err)
	}

	chapters := map[string]bool{}
	for _, ch := range c.Chapters {
		chapters[ch.Slug+"/*"] = true
	}

	for key, reason := range keep {
		if _, ok := c.Lesson(key); !ok && !chapters[key] {
			t.Errorf("keep.json: %s is not a lesson or a chapter", key)
		}

		if reason == "" {
			t.Errorf("keep.json: %s has no reason", key)
		}
	}

	for _, l := range c.Lessons() {
		if lessonfix.Kept(keep, l) {
			continue
		}

		t.Run(l.ID, func(t *testing.T) {
			t.Parallel()

			changes, err := lessonfix.Fix(t.Context(), l)
			if err != nil {
				t.Fatal(err)
			}

			for _, ch := range changes {
				t.Errorf("go fix changes %s (solution: %v); run make lessonfix or list the lesson in internal/lessonfix/keep.json with the reason", ch.Name, ch.Solution)
			}
		})
	}
}
