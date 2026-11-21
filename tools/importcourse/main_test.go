package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const basicsArticle = `Basics.
What a program is made of.

The Go Authors
https://golang.org

* Hello

Say hello. The [[/tour/basics/2][next slide]] says it again.

.play basics/hello.go

* Hello

Twice.

.play basics/hello.go
`

const helloGo = "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hello\") }\n"

func write(t *testing.T, name, data string) {
	t.Helper()

	if err := writeFile(name, []byte(data)); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile(name) //nolint:gosec // G304: a file under the test's temporary directory
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// fixture is a course with one chapter: an imported Tour lesson, a second
// one from the next slide and a hand-written lesson between them.
func fixture(t *testing.T) config {
	t.Helper()

	root := t.TempDir()
	cfg := config{
		out:      filepath.Join(root, "content"),
		src:      filepath.Join(root, "src"),
		overlay:  filepath.Join(root, "overlay"),
		tourRefs: filepath.Join(root, "refs.json"),
	}

	write(t, filepath.Join(cfg.out, "course.json"), `{"title":"Test","parts":[{"title":"Part","chapters":[{"slug":"basics","title":"Basics","lessons":[`+
		`{"slug":"hello","from":["tour:basics/hello"]},"notes",{"slug":"hello-again","from":["tour:basics/hello-2"]}]}]}]}`)
	write(t, filepath.Join(cfg.out, "basics", "notes", "lesson.json"), `{"title":"Notes","kind":"text"}`)
	write(t, filepath.Join(cfg.out, "basics", "notes", "lesson.md"), "Hand-written.\n")
	write(t, filepath.Join(cfg.out, "basics", "hello", "stale.txt"), "left by an older import\n")

	write(t, filepath.Join(cfg.src, "website", "_content", "tour", "basics.article"), basicsArticle)
	write(t, filepath.Join(cfg.src, "website", "_content", "tour", "basics", "hello.go"), helloGo)

	write(t, filepath.Join(cfg.overlay, "go.mod"), "module lesson\n")
	write(t, filepath.Join(cfg.overlay, "basics", "hello", "code", "main_test.go"), "package main\n")
	write(t, filepath.Join(cfg.overlay, "basics", "hello", "solution", "main.go"), helloGo)
	write(t, cfg.tourRefs, `{"basics/hello":[{"title":"Go by Example: Hello World","url":"https://gobyexample.com/hello-world"}]}`)

	return cfg
}

func TestImportRewritesOnlyImportedLessons(t *testing.T) {
	t.Parallel()

	cfg := fixture(t)

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}

	if got := read(t, filepath.Join(cfg.out, "basics", "notes", "lesson.md")); got != "Hand-written.\n" {
		t.Fatalf("hand-written lesson.md = %q, want it unchanged", got)
	}

	if _, err := os.Stat(filepath.Join(cfg.out, "basics", "hello", "stale.txt")); !os.IsNotExist(err) {
		t.Fatalf("stale.txt: %v, want the imported lesson's directory rebuilt from scratch", err)
	}

	if got := read(t, filepath.Join(cfg.out, "basics", "hello", "code", "main.go")); got != helloGo {
		t.Fatalf("code/main.go = %q, want the slide's program", got)
	}

	var meta struct {
		Kind       string      `json:"kind"`
		Sources    []reference `json:"sources"`
		References []reference `json:"references"`
	}
	if err := json.Unmarshal([]byte(read(t, filepath.Join(cfg.out, "basics", "hello", "lesson.json"))), &meta); err != nil {
		t.Fatal(err)
	}

	if meta.Kind != "exercise" || len(meta.Sources) != 1 || meta.Sources[0].URL != "https://go.dev/tour/basics/1" || len(meta.References) != 1 {
		t.Fatalf("lesson.json = %+v, want an exercise (the overlay adds tests) with the slide as source and one reference", meta)
	}

	if md := read(t, filepath.Join(cfg.out, "basics", "hello", "lesson.md")); !strings.Contains(md, "[next slide](#/basics/hello-again)") {
		t.Fatalf("lesson.md = %q, want the link to slide 2 pointing at the course lesson", md)
	}
}

func TestImportRejectsOverlayForAHandWrittenLesson(t *testing.T) {
	t.Parallel()

	cfg := fixture(t)
	write(t, filepath.Join(cfg.overlay, "basics", "notes", "lesson.md"), "Replaced.\n")

	if err := run(cfg); err == nil || !strings.Contains(err.Error(), "not inside an imported lesson") {
		t.Fatalf("run error = %v, want the overlay for a hand-written lesson refused", err)
	}
}

func TestImportRejectsAnUnknownSlide(t *testing.T) {
	t.Parallel()

	cfg := fixture(t)
	write(t, filepath.Join(cfg.out, "course.json"), `{"title":"Test","parts":[{"title":"Part","chapters":[{"slug":"basics","title":"Basics","lessons":[`+
		`{"slug":"hello","from":["tour:basics/goodbye"]},"notes"]}]}]}`)

	if err := run(cfg); err == nil || !strings.Contains(err.Error(), `no slide "goodbye"`) {
		t.Fatalf("run error = %v, want the unknown slide named", err)
	}
}

func TestImportMergesTheOverlaysLessonJSON(t *testing.T) {
	t.Parallel()

	cfg := fixture(t)
	write(t, filepath.Join(cfg.overlay, "basics", "hello", "lesson.json"), `{"exitCode":2,"reason":"It panics on purpose.","references":null}`)

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}

	var meta map[string]any
	if err := json.Unmarshal([]byte(read(t, filepath.Join(cfg.out, "basics", "hello", "lesson.json"))), &meta); err != nil {
		t.Fatal(err)
	}

	if meta["exitCode"] != 2.0 || meta["reason"] != "It panics on purpose." || meta["sources"] == nil || meta["references"] != nil {
		t.Fatalf("lesson.json = %v, want exitCode and reason added, sources kept and references removed", meta)
	}
}

func TestImportAppliesTheOverlaysEdits(t *testing.T) {
	t.Parallel()

	cfg := fixture(t)
	write(t, filepath.Join(cfg.overlay, "basics", "hello", "edits.json"),
		`[{"file":"lesson.md","old":"Say hello.","new":"Say hello to Go."},{"file":"code/main.go","old":"\"hello\"","new":"\"hello, Go\""}]`)

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}

	if md := read(t, filepath.Join(cfg.out, "basics", "hello", "lesson.md")); !strings.Contains(md, "Say hello to Go.") {
		t.Fatalf("lesson.md = %q, want the edit applied", md)
	}

	if code := read(t, filepath.Join(cfg.out, "basics", "hello", "code", "main.go")); !strings.Contains(code, `"hello, Go"`) {
		t.Fatalf("code/main.go = %q, want the edit applied", code)
	}

	if _, err := os.Stat(filepath.Join(cfg.out, "basics", "hello", "edits.json")); !os.IsNotExist(err) {
		t.Fatalf("edits.json: %v, want it kept out of the lesson", err)
	}
}

func TestImportRejectsAnEditThatDoesNotMatchOnce(t *testing.T) {
	t.Parallel()

	for name, edits := range map[string]string{
		"missing":   `[{"file":"lesson.md","old":"Say goodbye.","new":"x"}]`,
		"ambiguous": `[{"file":"code/main.go","old":"\"","new":"x"}]`,
		"outside":   `[{"file":"../notes/lesson.md","old":"Hand","new":"x"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg := fixture(t)
			write(t, filepath.Join(cfg.overlay, "basics", "hello", "edits.json"), edits)

			if err := run(cfg); err == nil || !strings.Contains(err.Error(), "edit 0") {
				t.Fatalf("run error = %v, want edit 0 refused", err)
			}
		})
	}
}
