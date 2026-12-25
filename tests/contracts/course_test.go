// Package contracts checks what the page, a terminal and an AI assistant get
// from the course, through the same wiring as the command.
package contracts_test

import (
	"testing"
	"testing/fstest"

	"github.com/DevWolk/go-course/internal/app"
	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

const (
	exercise = "intro/add"
	solved   = "package main\n\nfunc Add(a, b int) int { return a + b }\n\nfunc main() {}\n"
)

// openCourse opens a course whose only chapter, intro, has the lessons that
// slugs lists as JSON. files are the lessons' files.
func openCourse(t *testing.T, slugs string, files fstest.MapFS) *app.App {
	t.Helper()

	files["course.json"] = &fstest.MapFile{Data: []byte(`{"title":"Test course","parts":[{"title":"Part","chapters":[` +
		`{"slug":"intro","title":"Intro","lessons":` + slugs + `}]}]}`)}

	c, err := content.Load(files)
	if err != nil {
		t.Fatal(err)
	}

	a, err := app.New(c, t.TempDir(), runner.Runner{})
	if err != nil {
		t.Fatal(err)
	}

	return a
}

// addFiles is an exercise with a failing test.
func addFiles() fstest.MapFS {
	return fstest.MapFS{
		exercise + "/lesson.json":       {Data: []byte(`{"title":"Add","kind":"exercise"}`)},
		exercise + "/lesson.md":         {Data: []byte("Write Add.\n")},
		exercise + "/code/main.go":      {Data: []byte("package main\n\nfunc Add(a, b int) int { return 0 }\n\nfunc main() {}\n")},
		exercise + "/code/main_test.go": {Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif got := Add(2, 3); got != 5 {\n\t\tt.Fatalf(\"Add(2, 3) = %d, want 5\", got)\n\t}\n}\n")},
		exercise + "/solution/main.go":  {Data: []byte(solved)},
	}
}
