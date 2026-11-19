package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestChapterTextRewritesLinksAndImages(t *testing.T) {
	t.Parallel()

	c := &lgwtChapter{
		name:   "reflection",
		commit: "abc",
		md: "# Reflection\n\n**[Code](https://github.com/quii/learn-go-with-tests/tree/main/reflection)**\n\n" +
			"See [mocking](mocking.md), [time](./time.md#top), [DI](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/dependency-injection) " +
			"and [Go](https://go.dev).\n\n![a diagram](https://i.imgur.com/x.png) <u>Really</u>.\n\n## Write the test first\n\n```go\n# [not](a.md)\n```\n",
		lessons: map[string]string{"mocking": "test-first/spies", "dependency-injection": "test-first/inject-the-writer"},
	}

	got, err := c.text(1)
	if err != nil {
		t.Fatal(err)
	}

	want := "**[Code](https://github.com/quii/learn-go-with-tests/tree/abc/reflection)**\n\n" +
		"See [mocking](#/test-first/spies), [time](https://github.com/quii/learn-go-with-tests/blob/abc/time.md#top), [DI](#/test-first/inject-the-writer) " +
		"and [Go](https://go.dev).\n\n[Figure: a diagram](https://i.imgur.com/x.png) *Really*.\n\n### Write the test first\n\n```go\n# [not](a.md)\n```"
	if got != want {
		t.Fatalf("text =\n%s\nwant\n%s", got, want)
	}

	c.md = "# T\n\n<details>hidden</details>\n"
	if _, err := c.text(0); err == nil || !strings.Contains(err.Error(), "<details>") {
		t.Fatalf("text = %v, want an error naming the HTML", err)
	}
}

func TestPanicStubKeepsSignaturesAndUsedImports(t *testing.T) {
	t.Parallel()

	src := "package main\n\nimport (\n\t\"fmt\"\n\t\"time\"\n)\n\n// After waits.\nfunc After(d time.Duration) string {\n\treturn fmt.Sprint(d)\n}\n"

	got, err := panicStub([]byte(src))
	if err != nil {
		t.Fatal(err)
	}

	want := "package main\n\nimport (\n\t\"time\"\n)\n\n// After waits.\nfunc After(d time.Duration) string {\n\tpanic(\"TODO\")\n}\n"
	if string(got) != want {
		t.Fatalf("panicStub =\n%s\nwant\n%s", got, want)
	}
}

func TestImportBuildsLearnGoWithTestsLessons(t *testing.T) {
	t.Parallel()

	cfg := fixture(t)
	cfg.commits = map[string]string{"learn-go-with-tests": "abc"}
	book := filepath.Join(cfg.src, "learn-go-with-tests")
	walkGo := "package main\n\nimport \"reflect\"\n\n// walk calls fn with x as a string.\nfunc walk(x any, fn func(string)) {\n\tfn(reflect.ValueOf(x).String())\n}\n"

	write(t, filepath.Join(cfg.out, "course.json"), `{"title":"Test","parts":[{"title":"Part","chapters":[{"slug":"basics","title":"Basics","lessons":[`+
		`{"slug":"hello","from":["tour:basics/hello"]},"notes",{"slug":"walk","from":["lgwt:reflection:reflection/v2"]},{"slug":"advice","from":["lgwt:anti-patterns"]}]}]}]}`)
	write(t, filepath.Join(cfg.out, "basics", "notes", "lesson.json"), `{"title":"Notes","kind":"text","sources":[{"title":"Mocking","url":"https://github.com/quii/learn-go-with-tests/blob/abc/mocking.md","license":"MIT"}]}`)
	write(t, filepath.Join(book, "reflection.md"), "# Reflection\n\nSee [the advice](anti-patterns.md), [mocks](mocking.md) and [maps](maps.md).\n")
	write(t, filepath.Join(book, "anti-patterns.md"), "# TDD Anti-patterns\n\nAdvice.\n")
	write(t, filepath.Join(book, "reflection", "v2", "reflection.go"), walkGo)
	write(t, filepath.Join(book, "reflection", "v2", "reflection_test.go"), "package main\n\nimport \"testing\"\n\nfunc TestWalk(t *testing.T) {}\n")

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}

	walk := filepath.Join(cfg.out, "basics", "walk")

	if got, want := read(t, filepath.Join(walk, "lesson.md")), "See [the advice](#/basics/advice), [mocks](#/basics/notes) and [maps](https://github.com/quii/learn-go-with-tests/blob/abc/maps.md).\n"; got != want {
		t.Errorf("lesson.md = %q, want %q", got, want)
	}

	if got, want := read(t, filepath.Join(walk, "code", "reflection.go")), "package main\n\n// walk calls fn with x as a string.\nfunc walk(x any, fn func(string)) {\n\t// TODO: implement\n}\n"; got != want {
		t.Errorf("stub =\n%s\nwant\n%s", got, want)
	}

	if got := read(t, filepath.Join(walk, "solution", "reflection.go")); got != walkGo {
		t.Errorf("solution =\n%s\nwant the chapter's code", got)
	}

	for dir, want := range map[string]string{walk: `"kind": "exercise"`, filepath.Join(cfg.out, "basics", "advice"): `"title": "TDD Anti-patterns"`} {
		if meta := read(t, filepath.Join(dir, "lesson.json")); !strings.Contains(meta, want) || !strings.Contains(meta, "learn-go-with-tests/blob/abc/") {
			t.Errorf("%s lesson.json = %s, want %s and a source at the pinned commit", dir, meta, want)
		}
	}
}
