package workspace_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/workspace"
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

	if _, err := s.Save(l, "main.go", []byte("package main // mine\n"), ""); err != nil {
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

// prepared prepares l and returns its directory.
func prepared(t *testing.T, s *workspace.Store, l *content.Lesson) string {
	t.Helper()

	dir, err := s.Prepare(l)
	if err != nil {
		t.Fatal(err)
	}

	return dir
}

const (
	startV1 = "package main // start\n"
	startV2 = "package main // start v2\n"
	mine    = "package main // mine\n"
)

func TestPrepareUpdatesStartingCodeTheLearnerHasNotChanged(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()
	name := filepath.Join(prepared(t, s, l), "main.go")

	l.Files[0].Data = []byte(startV2)
	prepared(t, s, l)

	if got := read(t, name); got != startV2 {
		t.Fatalf("main.go = %q, want the newer starting code", got)
	}
}

func TestPrepareKeepsAnEditWhenTheStartingCodeChanges(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()
	name := filepath.Join(prepared(t, s, l), "main.go")

	if _, err := s.Save(l, "main.go", []byte(mine), ""); err != nil {
		t.Fatal(err)
	}

	l.Files[0].Data = []byte(startV2)
	prepared(t, s, l)

	if got := read(t, name); got != mine {
		t.Fatalf("main.go = %q, want the learner's edit", got)
	}

	// After Reset the file is starting code again and follows the lesson.
	if err := s.Reset(l); err != nil {
		t.Fatal(err)
	}

	if got := read(t, name); got != startV2 {
		t.Fatalf("main.go after Reset = %q, want the newer starting code", got)
	}

	l.Files[0].Data = []byte("package main // start v3\n")
	prepared(t, s, l)

	if got := read(t, name); got != "package main // start v3\n" {
		t.Fatalf("main.go = %q, want the update after Reset", got)
	}
}

// An open page still shows the old starting code when the course is updated;
// what the learner types there is saved.
func TestSaveAcceptsAnEditOfOlderStartingCode(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()
	name := filepath.Join(prepared(t, s, l), "main.go")

	l.Files[0].Data = []byte(startV2)

	if _, err := s.Save(l, "main.go", []byte(mine), workspace.Version([]byte(startV1))); err != nil {
		t.Fatal(err)
	}

	prepared(t, s, l)

	if got := read(t, name); got != mine {
		t.Fatalf("main.go = %q, want the learner's edit", got)
	}
}

func TestPrepareRemovesFilesTheLessonNoLongerHas(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()
	l.Files = append(l.Files,
		content.File{Name: "old.go", Data: []byte("package main\n"), Editable: true},
		content.File{Name: "old_test.go", Data: []byte("package main\n")},
		content.File{Name: "edited.go", Data: []byte("package main\n"), Editable: true})
	dir := prepared(t, s, l)

	if _, err := s.Save(l, "edited.go", []byte(mine), ""); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "notes.go"), []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}

	l.Files = l.Files[:3]
	prepared(t, s, l)
	prepared(t, s, l)

	for name, want := range map[string]bool{"main.go": true, "old.go": false, "old_test.go": false, "edited.go": true, "notes.go": true} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != want {
			t.Errorf("%s: %v, want it there: %v", name, err, want)
		}
	}
}

// watch runs a lesson again when an editable file has a new modification time,
// and every run prepares the lesson.
func TestPrepareDoesNotTouchCurrentStartingCode(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()
	name := filepath.Join(prepared(t, s, l), "main.go")
	old := time.Now().Add(-time.Hour).Truncate(time.Second)

	if err := os.Chtimes(name, old, old); err != nil {
		t.Fatal(err)
	}

	prepared(t, s, l)

	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}

	if !info.ModTime().Equal(old) {
		t.Fatalf("main.go was written again at %v", info.ModTime())
	}
}

func TestSaveRefusesReadOnlyAndUnknownFiles(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()

	for _, name := range []string{"main_test.go", "pic/pic.go", "../escape.go", "other.go"} {
		if _, err := s.Save(l, name, []byte("x"), ""); !errors.Is(err, workspace.ErrReadOnly) {
			t.Errorf("Save(%q) = %v, want ErrReadOnly", name, err)
		}
	}
}

func TestResetRestoresStartingCode(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()

	if _, err := s.Save(l, "main.go", []byte("package main // mine\n"), ""); err != nil {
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

func TestFingerprintChangesWithTheLearnersFiles(t *testing.T) {
	t.Parallel()

	s := open(t)
	l := testLesson()
	dir := s.Dir(l)

	missing := s.Fingerprint(l)
	if !strings.Contains(missing, "main.go:missing") {
		t.Fatalf("fingerprint = %q, want a missing file noted", missing)
	}

	name := filepath.Join(prepared(t, s, l), "main.go")
	if err := os.WriteFile(name, []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	first := s.Fingerprint(l)
	if first == missing {
		t.Fatal("creating main.go did not change the fingerprint")
	}

	later := time.Now().Add(time.Second)
	if err := os.Chtimes(name, later, later); err != nil {
		t.Fatal(err)
	}

	if s.Fingerprint(l) == first {
		t.Fatal("saving main.go did not change the fingerprint")
	}

	if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(s.Fingerprint(l), "main_test.go") {
		t.Fatal("read-only files must not trigger a rerun")
	}
}
