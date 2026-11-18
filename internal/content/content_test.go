package content_test

import (
	"strings"
	"testing"
	"testing/fstest"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/content"
)

func TestShippedCourseLoads(t *testing.T) {
	t.Parallel()

	c, err := content.Load(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	lessons := c.Lessons()
	if len(lessons) < 90 {
		t.Fatalf("course has %d lessons, want the whole Tour of Go and more", len(lessons))
	}

	first := lessons[0]
	if prev, next := c.Neighbours(first.ID); prev != nil || next == nil {
		t.Fatalf("first lesson %s: prev %v, next %v", first.ID, prev, next)
	}

	for _, l := range lessons {
		if len(l.Sources) == 0 && strings.HasPrefix(l.ID, "basics/") {
			t.Errorf("%s: imported Tour lesson has no source link", l.ID)
		}
	}
}

const (
	fMeta = "lesson.json"
	fBody = "lesson.md"
	fMain = "code/main.go"
	fTest = "code/main_test.go"

	pkgMain = "package main"
)

func lessonFS(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"course.json":           {Data: []byte(`{"title":"Test"}`)},
		"01-intro/chapter.json": {Data: []byte(`{"title":"Intro"}`)},
	}
	for name, data := range files {
		fsys["01-intro/01-first/"+name] = &fstest.MapFile{Data: []byte(data)}
	}

	return fsys
}

func TestLoadBuildsIDsAndEditableFiles(t *testing.T) {
	t.Parallel()

	c, err := content.Load(lessonFS(map[string]string{
		fMeta:                   `{"title":"First","kind":"exercise"}`,
		fBody:                   "Text.",
		fMain:                   pkgMain,
		fTest:                   pkgMain,
		"code/pic/pic.go":       "package pic",
		"solution/main.go":      pkgMain,
		"code/notes_test.go":    pkgMain,
		"code/zz_helper.go":     pkgMain,
		"code/pic/pic_extra.go": "package pic",
	}))
	if err != nil {
		t.Fatal(err)
	}

	l, ok := c.Lesson("intro/first")
	if !ok {
		t.Fatal("lesson intro/first not found")
	}

	var editable []string

	for _, f := range l.Files {
		if f.Editable {
			editable = append(editable, f.Name)
		}
	}

	if got := strings.Join(editable, ","); got != "main.go,zz_helper.go" {
		t.Fatalf("editable files = %s, want main.go,zz_helper.go", got)
	}

	if l.Files[0].Name != "main.go" {
		t.Fatalf("first file = %s, want an editable file first", l.Files[0].Name)
	}
}

func TestLoadRejectsBrokenLessons(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		files map[string]string
		want  string
	}{
		"exercise without tests": {
			files: map[string]string{fMeta: `{"title":"T","kind":"exercise"}`, fBody: "x", fMain: pkgMain, "solution/main.go": pkgMain},
			want:  "exercise has no tests",
		},
		"exercise without solution": {
			files: map[string]string{fMeta: `{"title":"T","kind":"exercise"}`, fBody: "x", fMain: pkgMain, fTest: pkgMain},
			want:  "exercise has no solution",
		},
		"solution for a read-only file": {
			files: map[string]string{fMeta: `{"title":"T","kind":"exercise"}`, fBody: "x", fMain: pkgMain, fTest: pkgMain, "solution/main_test.go": pkgMain},
			want:  "does not replace an editable file",
		},
		"text lesson with code": {
			files: map[string]string{fMeta: `{"title":"T","kind":"text"}`, fBody: "x", fMain: pkgMain},
			want:  "text lesson has code",
		},
		"unknown field": {
			files: map[string]string{fMeta: `{"title":"T","kind":"text","extra":1}`, fBody: "x"},
			want:  "unknown field",
		},
		"plain http link": {
			files: map[string]string{fMeta: `{"title":"T","kind":"text","references":[{"title":"x","url":"http://example.com"}]}`, fBody: "x"},
			want:  "https URL",
		},
		"expectation on an exercise": {
			files: map[string]string{fMeta: `{"title":"T","kind":"exercise","expect":"no-run"}`, fBody: "x", fMain: pkgMain, fTest: pkgMain, "solution/main.go": pkgMain},
			want:  "only for examples",
		},
		"file name with a space": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example"}`, fBody: "x", "code/my file.go": pkgMain},
			want:  "unsupported file name",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := content.Load(lessonFS(tc.files))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load error = %v, want it to mention %q", err, tc.want)
			}
		})
	}
}

func TestLoadRejectsUnorderedDirectories(t *testing.T) {
	t.Parallel()

	fsys := lessonFS(map[string]string{fMeta: `{"title":"T","kind":"text"}`, fBody: "x"})
	fsys["intro/chapter.json"] = &fstest.MapFile{Data: []byte(`{"title":"X"}`)}

	if _, err := content.Load(fsys); err == nil || !strings.Contains(err.Error(), "NN-slug") {
		t.Fatalf("Load error = %v, want a directory naming error", err)
	}
}

func TestLoadRejectsTwoChaptersWithOneSlug(t *testing.T) {
	t.Parallel()

	fsys := lessonFS(map[string]string{fMeta: `{"title":"T","kind":"text"}`, fBody: "x"})
	fsys["02-intro/chapter.json"] = &fstest.MapFile{Data: []byte(`{"title":"Intro again"}`)}
	fsys["02-intro/01-second/lesson.json"] = &fstest.MapFile{Data: []byte(`{"title":"T","kind":"text"}`)}
	fsys["02-intro/01-second/lesson.md"] = &fstest.MapFile{Data: []byte("x")}

	if _, err := content.Load(fsys); err == nil || !strings.Contains(err.Error(), `chapter slug "intro" is already used`) {
		t.Fatalf("Load error = %v, want a duplicate chapter slug error", err)
	}
}
