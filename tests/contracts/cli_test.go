package contracts_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DevWolk/go-course/internal/app/cli"
	practicecli "github.com/DevWolk/go-course/internal/containers/practice/ui/cli"
	"github.com/DevWolk/go-course/internal/ship/clix"
)

const (
	wsFlag  = "-workspace"
	example = "basics/packages"
)

func TestCommandsFromTheTerminal(t *testing.T) {
	t.Parallel()

	ws := t.TempDir()

	var out, errOut bytes.Buffer

	if code := cli.Run("test", []string{wsFlag, ws, "list"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), example) {
		t.Fatalf("list: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := cli.Run("test", []string{wsFlag, ws, "run", example}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "My favorite number is") {
		t.Fatalf("run: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := cli.Run("test", []string{wsFlag, ws, "check", "flowcontrol/exercise-loops-and-functions"}, &out, &errOut); code != 1 || !strings.Contains(out.String(), "Sqrt(2) = 0, want within") {
		t.Fatalf("check the starting code: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := cli.Run("test", []string{wsFlag, ws, "run", "interfaces/type-assertions"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "exit status 2, as this lesson expects") {
		t.Fatalf("run an example that panics on purpose: %d %s %s", code, out.String(), errOut.String())
	}

	out.Reset()

	if code := cli.Run("test", []string{wsFlag, ws, "run", "basics/exported-names"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "does not build, as this lesson expects") {
		t.Fatalf("run an example that does not build on purpose: %d %s %s", code, out.String(), errOut.String())
	}

	errOut.Reset()

	if code := cli.Run("test", []string{wsFlag, ws, "check", example}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "not an exercise") {
		t.Fatalf("check an example: %d %s", code, errOut.String())
	}

	if code := cli.Run("test", []string{wsFlag, ws, "nonsense"}, &out, &errOut); code != 2 {
		t.Fatalf("unknown command: %d, want 2", code)
	}
}

func TestResetFromTheTerminal(t *testing.T) {
	t.Parallel()

	ws := t.TempDir()

	var out, errOut bytes.Buffer

	if code := cli.Run("test", []string{wsFlag, ws, "path", example}, &out, &errOut); code != 0 {
		t.Fatalf("path: %d %s", code, errOut.String())
	}

	name := filepath.Join(strings.TrimSpace(out.String()), "main.go")

	start, err := os.ReadFile(name) //nolint:gosec // G304: a file in the test's temporary workspace
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(name, []byte("package main // mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if code := cli.Run("test", []string{wsFlag, ws, "reset", example}, &out, &errOut); code != 0 {
		t.Fatalf("reset: %d %s", code, errOut.String())
	}

	if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, start) { //nolint:gosec // G304: a file in the test's temporary workspace
		t.Fatalf("after reset: %q %v, want the starting code", got, err)
	}
}

func TestCommandsSayWhatIsWrong(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"check", "no/such"}, `no lesson "no/such"; see gocourse list`},
		// 192.0.2.1 is no address of any machine, so the command ends even
		// if it tried to listen.
		{[]string{"serve", "-addr", "192.0.2.1:0"}, "listen on a loopback address only"},
	} {
		var out, errOut bytes.Buffer

		code := cli.Run("test", append([]string{wsFlag, t.TempDir()}, tt.args...), &out, &errOut)
		if code != 1 || !strings.Contains(errOut.String(), tt.want) {
			t.Errorf("%v: %d %q, want status 1 and %q", tt.args, code, errOut.String(), tt.want)
		}
	}
}

// stopAt ends a command when it has written the text.
type stopAt struct {
	bytes.Buffer

	text string
	stop func()
}

func (w *stopAt) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	if strings.Contains(w.String(), w.text) {
		w.stop()
	}

	return n, err
}

func TestWatchNamesTheNextLesson(t *testing.T) {
	t.Parallel()

	files := addFiles()
	files["intro/read/lesson.json"] = &fstest.MapFile{Data: []byte(`{"title":"Read","kind":"text"}`)}
	files["intro/read/lesson.md"] = &fstest.MapFile{Data: []byte("Text.\n")}
	a := openCourse(t, `["add","read"]`, files)

	if _, err := a.Workspace.Save.Run(exercise, "main.go", []byte(solved), ""); err != nil {
		t.Fatal(err)
	}

	ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()

	out := &stopAt{text: "All tests pass.\nNext lesson: intro/read (Read)\n", stop: stop}

	watch := practicecli.Command{Actions: a.Practice, Out: clix.NewPrinter(out), ErrOut: clix.NewPrinter(io.Discard)}
	if err := watch.Watch(ctx, exercise); err != nil || !strings.Contains(out.String(), out.text) {
		t.Fatalf("watch: %v %s", err, out.String())
	}
}
