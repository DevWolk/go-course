package practice_test

import (
	"errors"
	"testing"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/practice"
	"github.com/DevWolk/go-course/internal/containers/progress"
	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

const mainGo = "main.go"

// lab returns the actions on a course of one chapter, and the learner's files.
func lab(t *testing.T, lessons ...*content.Lesson) (practice.Actions, *workspace.Store) {
	t.Helper()

	root := t.TempDir()

	files, err := workspace.Open(root)
	if err != nil {
		t.Fatal(err)
	}

	done, err := progress.Open(root)
	if err != nil {
		t.Fatal(err)
	}

	return practice.New(content.NewCourse("Test", &content.Chapter{Lessons: lessons}), files, done, runner.Runner{}), files
}

func TestExampleIsDoneEvenWhenItFails(t *testing.T) {
	t.Parallel()

	l := &content.Lesson{ID: "intro/panic", Kind: content.KindExample, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() { panic(\"on purpose\") }\n"), Editable: true},
	}}
	do, _ := lab(t, l)

	out, err := do.Run.Run(t.Context(), l.ID)
	if err != nil {
		t.Fatal(err)
	}

	if out.Passed || !out.Done || out.OnPurpose {
		t.Fatalf("outcome = %+v, want a failed run that still completes the example", out)
	}
}

func TestExerciseIsDoneOnlyByPassingCheck(t *testing.T) {
	t.Parallel()

	l := &content.Lesson{ID: "intro/add", Kind: content.KindExercise, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true},
		{Name: "main_test.go", Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n")},
	}}
	do, _ := lab(t, l)

	out, err := do.Run.Run(t.Context(), l.ID)
	if err != nil || out.Done {
		t.Fatalf("run: %+v %v, want not done", out, err)
	}

	out, err = do.Check.Run(t.Context(), l.ID)
	if err != nil || !out.Passed || !out.Done {
		t.Fatalf("check: %+v %v, want done", out, err)
	}
}

func TestRequestsALessonCannotServe(t *testing.T) {
	t.Parallel()

	text := &content.Lesson{ID: "intro/read", Kind: content.KindText}
	example := &content.Lesson{ID: "intro/hello", Kind: content.KindExample, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true},
	}}
	do, _ := lab(t, text, example)

	if _, err := do.Run.Run(t.Context(), text.ID); !errors.Is(err, content.ErrNoCode) {
		t.Errorf("run a text lesson: %v, want ErrNoCode", err)
	}

	if _, err := do.Check.Run(t.Context(), example.ID); !errors.Is(err, practice.ErrNotExercise) {
		t.Errorf("check an example: %v, want ErrNotExercise", err)
	}
}

func TestRefactoringIsDoneOnlyAfterAChange(t *testing.T) {
	t.Parallel()

	l := &content.Lesson{ID: "intro/tidy", Kind: content.KindExercise, Expect: content.ExpectTestsPass, Files: []content.File{
		{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true},
		{Name: "main_test.go", Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n")},
	}}
	do, files := lab(t, l)

	out, err := do.Check.Run(t.Context(), l.ID)
	if err != nil || !out.Passed || out.Done {
		t.Fatalf("check of the starting code: %+v %v, want passed but not done", out, err)
	}

	if _, err := files.Save(l, mainGo, []byte("package main\n\n// main does nothing.\nfunc main() {}\n"), ""); err != nil {
		t.Fatal(err)
	}

	out, err = do.Check.Run(t.Context(), l.ID)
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
		do, _ := lab(t, l)

		out, err := do.Check.Run(t.Context(), l.ID)
		if err != nil || out.Done == race {
			t.Errorf("check with race %v: %+v %v, want done %v", race, out, err, !race)
		}
	}
}

func TestAnExampleFailsOnPurposeOnlyAsItsLessonDeclares(t *testing.T) {
	t.Parallel()

	const (
		panics = "package main\n\nfunc main() { panic(1) }\n"
		broken = "package main\n\nfunc main() { x }\n"
	)

	for name, tt := range map[string]struct {
		lesson content.Lesson
		code   string
		want   bool
	}{
		"the declared status":       {content.Lesson{Kind: content.KindExample, ExitCode: 2}, panics, true},
		"another status":            {content.Lesson{Kind: content.KindExample, ExitCode: 3}, panics, false},
		"no declared status":        {content.Lesson{Kind: content.KindExample}, panics, false},
		"a declared build error":    {content.Lesson{Kind: content.KindExample, Expect: content.ExpectBuildError}, broken, true},
		"another build error":       {content.Lesson{Kind: content.KindExample}, broken, false},
		"an exercise still to do":   {content.Lesson{Kind: content.KindExercise, ExitCode: 2}, panics, false},
		"an example that succeeded": {content.Lesson{Kind: content.KindExample}, "package main\n\nfunc main() {}\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			l := tt.lesson
			l.ID, l.Files = "intro/fails", []content.File{{Name: mainGo, Data: []byte(tt.code), Editable: true}}
			do, _ := lab(t, &l)

			out, err := do.Run.Run(t.Context(), l.ID)
			if err != nil || out.OnPurpose != tt.want {
				t.Fatalf("run: %+v %v, want on purpose: %v", out, err, tt.want)
			}
		})
	}
}

func TestWatchYieldsAtTheStartAndAfterAChange(t *testing.T) {
	t.Parallel()

	files := []content.File{{Name: mainGo, Data: []byte("package main\n\nfunc main() {}\n"), Editable: true}}
	first := &content.Lesson{ID: "intro/first", Kind: content.KindExample, Files: files}
	second := &content.Lesson{ID: "intro/second", Kind: content.KindExercise, Files: files}
	do, store := lab(t, first, second)

	w, err := do.Watch.Run(t.Context(), first.ID)
	if err != nil || w.Check || w.Next != second {
		t.Fatalf("watch: %+v %v, want an example with the next lesson", w, err)
	}

	times := 0

	for range w.Changes {
		if times++; times == 2 {
			break
		}

		if _, err := store.Save(first, mainGo, []byte("package main // mine\n"), ""); err != nil {
			t.Fatal(err)
		}
	}

	if w, err := do.Watch.Run(t.Context(), second.ID); err != nil || !w.Check || w.Next != nil {
		t.Fatalf("watch: %+v %v, want an exercise and no next lesson", w, err)
	}
}
