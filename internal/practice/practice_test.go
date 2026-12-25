package practice_test

import (
	"errors"
	"testing"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/practice"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/workspace"
)

const mainGo = "main.go"

func store(t *testing.T) *workspace.Store {
	t.Helper()

	s, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestExampleIsDoneEvenWhenItFails(t *testing.T) {
	t.Parallel()

	s := store(t)
	l := &content.Lesson{ID: "intro/panic", Kind: content.KindExample, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() { panic(\"on purpose\") }\n"), Editable: true},
	}}

	out, err := practice.Do(t.Context(), s, runner.Runner{}, l, false)
	if err != nil {
		t.Fatal(err)
	}

	if out.Passed || !out.Done {
		t.Fatalf("outcome = %+v, want a failed run that still completes the example", out)
	}
}

func TestExerciseIsDoneOnlyByPassingCheck(t *testing.T) {
	t.Parallel()

	s := store(t)
	l := &content.Lesson{ID: "intro/add", Kind: content.KindExercise, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true},
		{Name: "main_test.go", Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n")},
	}}

	out, err := practice.Do(t.Context(), s, runner.Runner{}, l, false)
	if err != nil || out.Done {
		t.Fatalf("run: %+v %v, want not done", out, err)
	}

	out, err = practice.Do(t.Context(), s, runner.Runner{}, l, true)
	if err != nil || !out.Passed || !out.Done {
		t.Fatalf("check: %+v %v, want done", out, err)
	}
}

func TestRequestsALessonCannotServe(t *testing.T) {
	t.Parallel()

	s := store(t)
	text := &content.Lesson{ID: "intro/read", Kind: content.KindText}
	example := &content.Lesson{ID: "intro/hello", Kind: content.KindExample, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true},
	}}

	if _, err := practice.Do(t.Context(), s, runner.Runner{}, text, false); !errors.Is(err, practice.ErrNoCode) {
		t.Errorf("run a text lesson: %v, want ErrNoCode", err)
	}

	if _, err := practice.Do(t.Context(), s, runner.Runner{}, example, true); !errors.Is(err, practice.ErrNotExercise) {
		t.Errorf("check an example: %v, want ErrNotExercise", err)
	}
}

func TestRefactoringIsDoneOnlyAfterAChange(t *testing.T) {
	t.Parallel()

	s := store(t)
	l := &content.Lesson{ID: "intro/tidy", Kind: content.KindExercise, Expect: content.ExpectTestsPass, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true},
		{Name: "main_test.go", Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n")},
	}}

	out, err := practice.Do(t.Context(), s, runner.Runner{}, l, true)
	if err != nil || !out.Passed || out.Done {
		t.Fatalf("check of the starting code: %+v %v, want passed but not done", out, err)
	}

	if err := s.Save(l, mainGo, []byte("package main\n\n// main does nothing.\nfunc main() {}\n")); err != nil {
		t.Fatal(err)
	}

	out, err = practice.Do(t.Context(), s, runner.Runner{}, l, true)
	if err != nil || !out.Passed || !out.Done {
		t.Fatalf("check after a change: %+v %v, want done", out, err)
	}
}

func TestAnExerciseWithRaceNeedsCodeWithoutADataRace(t *testing.T) {
	t.Parallel()

	const racy = `package main

import "sync"

func count() (n int) {
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { n = 1 })
	}
	wg.Wait()

	return n
}

func main() {}
`

	files := []content.File{
		{Name: mainGo, Data: []byte(racy), Editable: true},
		{Name: "main_test.go", Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) {\n\tif n := count(); n != 1 {\n\t\tt.Fatal(n)\n\t}\n}\n")},
	}

	for _, race := range []bool{false, true} {
		l := &content.Lesson{ID: "intro/count", Kind: content.KindExercise, Race: race, Files: files}

		out, err := practice.Do(t.Context(), store(t), runner.Runner{}, l, true)
		if err != nil || out.Done == race {
			t.Errorf("check with race %v: %+v %v, want done %v", race, out, err, !race)
		}
	}
}
