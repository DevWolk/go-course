package content_test

import (
	"fmt"
	"maps"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/containers/content"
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

	lay, err := content.ReadLayout(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	for _, p := range lay.Parts {
		for _, ch := range p.Chapters {
			for _, entry := range ch.Lessons {
				id := ch.Slug + "/" + entry.Slug
				if l, err := c.Lesson(id); len(entry.From) > 0 && (err != nil || len(l.Sources) == 0) {
					t.Errorf("%s: imported lesson has no source link", id)
				}
			}
		}
	}
}

var lessonLink = regexp.MustCompile(`\]\(#/([^)]*)\)`)

// TestShippedMemdbCopiesAreTheSame keeps the copies of the database driver
// that each lesson of the Databases chapter carries from drifting apart.
func TestShippedMemdbCopiesAreTheSame(t *testing.T) {
	t.Parallel()

	c, err := content.Load(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	copies := map[string]map[string]string{} // lesson ID -> file -> content

	for _, l := range c.Lessons() {
		for _, f := range l.Files {
			if strings.HasPrefix(f.Name, "memdb/") {
				if copies[l.ID] == nil {
					copies[l.ID] = map[string]string{}
				}

				copies[l.ID][f.Name] = string(f.Data)
			}
		}
	}

	const first = "databases/connecting"

	if len(copies[first]) == 0 || len(copies) < 2 {
		t.Fatalf("%d lessons have memdb, %s has %d files of it; want several copies", len(copies), first, len(copies[first]))
	}

	for id, files := range copies {
		if !maps.Equal(files, copies[first]) {
			t.Errorf("code/memdb of %s differs from %s", id, first)
		}
	}
}

// TestShippedLinksBetweenLessonsResolve checks every "#/chapter/lesson" link
// in lesson text, so moving a lesson cannot leave a link behind.
func TestShippedLinksBetweenLessonsResolve(t *testing.T) {
	t.Parallel()

	c, err := content.Load(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	links := 0

	for _, l := range c.Lessons() {
		targets := []string{}
		for _, m := range lessonLink.FindAllStringSubmatch(l.Body, -1) {
			targets = append(targets, m[1])
		}

		for _, r := range l.References {
			if id, ok := strings.CutPrefix(r.URL, "#/"); ok {
				targets = append(targets, id)
			}
		}

		for _, id := range targets {
			links++

			if _, err := c.Lesson(id); err != nil {
				t.Errorf("%s links to #/%s, which is not a lesson", l.ID, id)
			}
		}
	}

	if links == 0 {
		t.Fatal("found no links between lessons; the pattern may be wrong")
	}
}

const (
	fMeta = "lesson.json"
	fBody = "lesson.md"
	fMain = "code/main.go"
	fTest = "code/main_test.go"

	pkgMain = "package main"
)

const oneLesson = `{"title":"Test","parts":[{"title":"Part","chapters":[{"slug":"intro","title":"Intro","lessons":["first"]}]}]}`

func lessonFS(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{"course.json": {Data: []byte(oneLesson)}}
	for name, data := range files {
		fsys["intro/first/"+name] = &fstest.MapFile{Data: []byte(data)}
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

	l, err := c.Lesson("intro/first")
	if err != nil {
		t.Fatal(err)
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

func TestLoadMarksListedFilesReadOnly(t *testing.T) {
	t.Parallel()

	c, err := content.Load(lessonFS(map[string]string{
		fMeta:             `{"title":"First","kind":"exercise","readOnly":["common.go"]}`,
		fBody:             "Text.",
		"code/common.go":  pkgMain,
		"code/use.go":     pkgMain,
		fTest:             pkgMain,
		"solution/use.go": pkgMain,
	}))
	if err != nil {
		t.Fatal(err)
	}

	l, err := c.Lesson("intro/first")
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, f := range l.Files {
		names = append(names, fmt.Sprintf("%s:%t", f.Name, f.Editable))
	}

	if got := strings.Join(names, ","); got != "use.go:true,common.go:false,main_test.go:false" {
		t.Fatalf("files = %s, want use.go editable and first, common.go read-only", got)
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
		"lesson link as a source": {
			files: map[string]string{fMeta: `{"title":"T","kind":"text","sources":[{"title":"x","url":"#/intro/first"}]}`, fBody: "x"},
			want:  "https URL",
		},
		"retired expectation": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","expect":"no-run","reason":"r"}`, fBody: "x", fMain: pkgMain},
			want:  `unknown expect "no-run"`,
		},
		"expectation without a reason": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","exitCode":2}`, fBody: "x", fMain: pkgMain},
			want:  "need a reason",
		},
		"reason without an expectation": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","reason":"r"}`, fBody: "x", fMain: pkgMain},
			want:  "need a reason",
		},
		"exit status of code that does not build": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","expect":"build-error","exitCode":1,"reason":"r"}`, fBody: "x", fMain: pkgMain},
			want:  "has no exit status",
		},
		"passing tests in an example": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","expect":"tests-pass","reason":"r"}`, fBody: "x", fMain: pkgMain},
			want:  `only an exercise has tests, which expect "tests-pass" is about`,
		},
		"tests that do not build in an example": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","expect":"tests-build-error","reason":"r"}`, fBody: "x", fMain: pkgMain},
			want:  "only an exercise has tests",
		},
		"race detector for an example": {
			files: map[string]string{fMeta: `{"title":"T","kind":"example","race":true}`, fBody: "x", fMain: pkgMain},
			want:  "only an exercise has tests to run with the race detector",
		},
		"read-only test file": {
			files: map[string]string{fMeta: `{"title":"T","kind":"exercise","readOnly":["main_test.go"]}`, fBody: "x", fMain: pkgMain, fTest: pkgMain, "solution/main.go": pkgMain},
			want:  "readOnly: main_test.go is not an editable file",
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

func TestLoadFollowsTheLayout(t *testing.T) {
	t.Parallel()

	text := func(fsys fstest.MapFS, dir string) {
		fsys[dir+"/lesson.json"] = &fstest.MapFile{Data: []byte(`{"title":"T","kind":"text"}`)}
		fsys[dir+"/lesson.md"] = &fstest.MapFile{Data: []byte("x")}
	}

	fsys := fstest.MapFS{"course.json": {Data: []byte(`{"title":"Test","parts":[` +
		`{"title":"One","chapters":[{"slug":"b","title":"B","lessons":["z",{"slug":"a","from":["tour:x/a"]}]}]},` +
		`{"title":"Two","practice":true,"chapters":[{"slug":"a","title":"A","summary":"S","lessons":["m"]}]}]}`)}}
	text(fsys, "b/z")
	text(fsys, "b/a")
	text(fsys, "a/m")

	c, err := content.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}

	var ids []string
	for _, l := range c.Lessons() {
		ids = append(ids, l.ID)
	}

	if got := strings.Join(ids, ","); got != "b/z,b/a,a/m" {
		t.Fatalf("lessons = %s, want the layout's order b/z,b/a,a/m", got)
	}

	if ch := c.Chapters[1]; ch.Part != "Two" || ch.Title != "A" || ch.Summary != "S" || !ch.Practice {
		t.Fatalf("second chapter = %+v, want part Two, title A, summary S, practice", ch)
	}

	if c.Chapters[0].Practice {
		t.Fatal("first chapter is marked practice; its part is not")
	}

	lay, err := content.ReadLayout(fsys)
	if err != nil {
		t.Fatal(err)
	}

	if from := lay.Parts[0].Chapters[0].Lessons[1].From; len(from) != 1 || from[0] != "tour:x/a" {
		t.Fatalf("from = %v, want [tour:x/a]", from)
	}
}

func TestLoadRejectsLayoutMismatches(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		edit func(fstest.MapFS)
		want string
	}{
		"lesson directory not in the layout": {
			edit: func(fsys fstest.MapFS) {
				fsys["intro/stray/lesson.json"] = &fstest.MapFile{Data: []byte(`{"title":"T","kind":"text"}`)}
			},
			want: "directory intro/stray is not a lesson in course.json",
		},
		"chapter directory not in the layout": {
			edit: func(fsys fstest.MapFS) {
				fsys["extra/lesson/lesson.md"] = &fstest.MapFile{Data: []byte("x")}
			},
			want: "directory extra is not a chapter in course.json",
		},
		"layout entry without a directory": {
			edit: func(fsys fstest.MapFS) {
				fsys["course.json"] = &fstest.MapFile{Data: []byte(`{"title":"Test","parts":[{"title":"P","chapters":` +
					`[{"slug":"intro","title":"Intro","lessons":["first","missing"]}]}]}`)}
			},
			want: "lesson intro/missing is in course.json but has no directory",
		},
		"two chapters with one slug": {
			edit: func(fsys fstest.MapFS) {
				fsys["course.json"] = &fstest.MapFile{Data: []byte(`{"title":"Test","parts":[{"title":"P","chapters":` +
					`[{"slug":"intro","title":"Intro","lessons":["first"]},{"slug":"intro","title":"Again","lessons":["first"]}]}]}`)}
			},
			want: `chapter slug "intro" is already used`,
		},
		"slug that is not a URL path segment": {
			edit: func(fsys fstest.MapFS) {
				fsys["course.json"] = &fstest.MapFile{Data: []byte(`{"title":"Test","parts":[{"title":"P","chapters":` +
					`[{"slug":"Intro_1","title":"Intro","lessons":["first"]}]}]}`)}
			},
			want: "lower-case words joined by hyphens",
		},
		"imported entry without from": {
			edit: func(fsys fstest.MapFS) {
				fsys["course.json"] = &fstest.MapFile{Data: []byte(`{"title":"Test","parts":[{"title":"P","chapters":` +
					`[{"slug":"intro","title":"Intro","lessons":[{"slug":"first"}]}]}]}`)}
			},
			want: `needs "from"`,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fsys := lessonFS(map[string]string{fMeta: `{"title":"T","kind":"text"}`, fBody: "x"})
			tc.edit(fsys)

			if _, err := content.Load(fsys); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load error = %v, want it to mention %q", err, tc.want)
			}
		})
	}
}
