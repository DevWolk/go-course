package workspace_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/workspace"
)

func testLesson() *content.Lesson {
	return &content.Lesson{
		ID:   "intro/first",
		Kind: content.KindExercise,
		Files: []content.File{
			{Name: "main.go", Data: []byte("package main // start\n"), Editable: true},
			{Name: "main_test.go", Data: []byte("package main // tests v1\n")},
			{Name: "pic/pic.go", Data: []byte("package pic\n")},
		},
	}
}

func open(t *testing.T) *workspace.Store {
	t.Helper()

	s, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func read(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile(name) //nolint:gosec // G304: a file in the test's temporary workspace
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func TestPrepareKeepsEditsAndRefreshesReadOnlyFiles(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()

	dir, err := s.Prepare(l)
	if err != nil {
		t.Fatal(err)
	}

	if got := read(t, filepath.Join(dir, "go.mod")); got != workspace.GoMod() {
		t.Fatalf("go.mod = %q", got)
	}

	if err := s.Save(l, "main.go", []byte("package main // mine\n")); err != nil {
		t.Fatal(err)
	}

	l.Files[1].Data = []byte("package main // tests v2\n")

	if _, err := s.Prepare(l); err != nil {
		t.Fatal(err)
	}

	if got := read(t, filepath.Join(dir, "main.go")); got != "package main // mine\n" {
		t.Fatalf("main.go = %q, want the learner's edit kept", got)
	}

	if got := read(t, filepath.Join(dir, "main_test.go")); got != "package main // tests v2\n" {
		t.Fatalf("main_test.go = %q, want the course's current tests", got)
	}

	if got := read(t, filepath.Join(dir, "pic", "pic.go")); got != "package pic\n" {
		t.Fatalf("pic/pic.go = %q", got)
	}
}

func TestSaveRefusesReadOnlyAndUnknownFiles(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()

	for _, name := range []string{"main_test.go", "pic/pic.go", "../escape.go", "other.go"} {
		if err := s.Save(l, name, []byte("x")); !errors.Is(err, workspace.ErrReadOnly) {
			t.Errorf("Save(%q) = %v, want ErrReadOnly", name, err)
		}
	}
}

func TestResetRestoresStartingCode(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()

	if err := s.Save(l, "main.go", []byte("package main // mine\n")); err != nil {
		t.Fatal(err)
	}

	if err := s.Reset(l); err != nil {
		t.Fatal(err)
	}

	files, err := s.Files(l)
	if err != nil {
		t.Fatal(err)
	}

	if files[0].Name != "main.go" || files[0].Content != "package main // start\n" || !files[0].Editable {
		t.Fatalf("after reset: %+v", files[0])
	}
}

func TestProgressIsRecordedOnce(t *testing.T) {
	t.Parallel()

	s := open(t)
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	if err := s.MarkDone("intro/first", first); err != nil {
		t.Fatal(err)
	}

	if err := s.MarkDone("intro/first", first.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	p, err := s.Progress()
	if err != nil {
		t.Fatal(err)
	}

	if st := p["intro/first"]; !st.Done || !st.At.Equal(first) {
		t.Fatalf("progress = %+v, want done at the first completion", st)
	}
}

func TestProgressKeepsCompletionsFromTwoProcesses(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	// Two stores on one root stand for the web UI and watch: separate
	// processes, so no shared mutex.
	a, err := workspace.Open(root)
	if err != nil {
		t.Fatal(err)
	}

	b, err := workspace.Open(root)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	for i := range 40 {
		s := a
		if i%2 == 1 {
			s = b
		}

		wg.Go(func() {
			if err := s.MarkDone(fmt.Sprintf("c/l%d", i), time.Now()); err != nil {
				t.Error(err)
			}
		})
	}

	wg.Wait()

	p, err := a.Progress()
	if err != nil {
		t.Fatal(err)
	}

	if len(p) != 40 {
		t.Fatalf("progress has %d lessons, want 40", len(p))
	}
}
