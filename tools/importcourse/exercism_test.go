package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const stubFile = "stub.go"

func TestZeroStubsReturnZeroValues(t *testing.T) {
	t.Parallel()

	stub := `package main

import "time"

type Point struct{ X, Y int }

type Level int

func Name() string { panic("Please implement the Name function") }

func Both() (int, error) {
	panic("Please implement the Both function")
}

func Where() (Point, time.Time, Level, []string, bool) {
	panic("Please implement the Where function")
}

func Named() (n int) {
	panic("Please implement the Named function")
}

func Done(s string) {
	panic("Please implement the Done function")
}

func Kept() int {
	x := 1
	return x
}

func First[T any](s []T) T {
	panic("Please implement the First function")
}
`
	code := map[string][]byte{stubFile: []byte(stub), "stub_test.go": []byte("package main\n\nthis is not even Go\n")}

	if err := zeroStubs(code, []string{stubFile}); err != nil {
		t.Fatal(err)
	}

	got := string(code[stubFile])

	for _, want := range []string{
		`return "" // TODO`,
		"return 0, nil // TODO",
		"return Point{}, time.Time{}, 0, nil, false // TODO",
		"\treturn // TODO",
		"func Done(s string) {\n\t// TODO: implement\n}",
		"x := 1\n\treturn x",
		"return *new(T) // TODO",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("stub lacks %q:\n%s", want, got)
		}
	}

	if strings.Contains(got, "panic(") {
		t.Errorf("a panic is left:\n%s", got)
	}
}

func TestZeroStubsNeedAStubThatTypeChecks(t *testing.T) {
	t.Parallel()

	code := map[string][]byte{stubFile: []byte("package main\n\n// TODO: define the 'OvenTime' constant\n\nfunc Remaining(actual int) int {\n\treturn OvenTime - actual\n}\n")}

	if err := zeroStubs(code, []string{stubFile}); !errors.Is(err, errUntyped) {
		t.Fatalf("zeroStubs = %v, want errUntyped", err)
	}
}

func TestExerciseTextOpening(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	docs := map[string]string{
		"introduction.md": "# Introduction\n\nConstants.",
		"instructions.md": "# Instructions\n\nCook.\n\n## 1. Bake",
		"hints.md":        "# Hints\n\n## 1. Bake\n\nUse a constant.",
	}

	if err := os.MkdirAll(filepath.Join(dir, ".docs"), 0o750); err != nil {
		t.Fatal(err)
	}

	for name, text := range docs {
		if err := os.WriteFile(filepath.Join(dir, ".docs", name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	e := &exercise{name: "Lasagna", dir: dir}

	for _, tc := range []struct {
		name          string
		afterExamples bool
		intro         string
		want          string
	}{
		{"after examples", true, "Ignored.", "## Exercise: Lasagna\n\nCook.\n\n### 1. Bake\n\n### Hints\n\n#### 1. Bake\n\nUse a constant.\n"},
		{"with the course's intro", false, "See [Constants](#/basics/constants).\n", "See [Constants](#/basics/constants).\n\nCook.\n\n## 1. Bake\n\n## Hints\n\n### 1. Bake\n\nUse a constant.\n"},
		{"with Exercism's introduction", false, "", "Constants.\n\nCook.\n\n## 1. Bake\n\n## Hints\n\n### 1. Bake\n\nUse a constant.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := e.text(tc.afterExamples, tc.intro)
			if err != nil {
				t.Fatal(err)
			}

			if got != tc.want {
				t.Fatalf("text =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestDeclareMissingTakesDeclarationsFromTheSolution(t *testing.T) {
	t.Parallel()

	code := map[string][]byte{stubFile: []byte("package main\n\n// Define the Number type here.\n\nfunc (n Number) Turn(d Dir) (Number, error) {\n\treturn n, ErrNoTurn\n}\n")}
	solution := map[string][]byte{stubFile: []byte("package main\n\nimport \"errors\"\n\n// Number is a complex number.\ntype Number struct {\n\tre, im float64\n}\n\n// Dir is a direction.\ntype Dir int\n\nvar (\n\tErrNoTurn = errors.New(\"no turn\")\n\tunused    = 1\n)\n")}

	if err := declareMissing(code, []string{stubFile}, solution); err != nil {
		t.Fatal(err)
	}

	want := "package main\n\nimport \"errors\"\n\n// Dir is a direction.\ntype Dir int\n\nvar (\n\tErrNoTurn = errors.New(\"no turn\")\n\tunused    = 1\n)\n\n// Define the Number type here.\ntype Number struct {\n\t// TODO: add the fields\n}\n\nfunc (n Number) Turn(d Dir) (Number, error) {\n\treturn n, ErrNoTurn\n}\n"
	if got := string(code[stubFile]); got != want {
		t.Fatalf("stub =\n%s\nwant\n%s", got, want)
	}
}

func TestDemoteMovesHeadingsDown(t *testing.T) {
	t.Parallel()

	md := "# Instructions\n\nIntro.\n\n## 1. Do it\n\n```go\n# not a heading\n```\n"
	if got, want := demote(md, 1), "Intro.\n\n### 1. Do it\n\n```go\n# not a heading\n```"; got != want {
		t.Fatalf("demote = %q, want %q", got, want)
	}
}

func TestAdmonitionsBecomeBlockQuotes(t *testing.T) {
	t.Parallel()

	md := "Text.\n\n~~~~exercism/caution\n First line.\n\n Second line.\n ~~~~\n\nMore."

	got, err := admonitions(md)
	if err != nil {
		t.Fatal(err)
	}

	if want := "Text.\n\n> **Caution**\n>\n> First line.\n>\n> Second line.\n\nMore."; got != want {
		t.Fatalf("admonitions = %q, want %q", got, want)
	}

	if _, err := admonitions("~~~~exercism/note\nOpen."); err == nil {
		t.Fatal("admonitions accepted a block that is not closed")
	}
}

func TestToMainRenamesOnlyThePackageClause(t *testing.T) {
	t.Parallel()

	got := string(toMain([]byte("// Package cards is about cards.\npackage cards\n\n// package cards in a comment stays.\n")))
	if want := "// Package cards is about cards.\npackage main\n\n// package cards in a comment stays.\n"; got != want {
		t.Fatalf("toMain = %q, want %q", got, want)
	}
}

func TestTidyFilesDropsTheGeneratorNoteFromTests(t *testing.T) {
	t.Parallel()

	const name = "cases_test.go"

	code := map[string][]byte{name: []byte(`package main

// This is an auto-generated file. Do not change it manually. Run the generator to update the file.
// See https://github.com/exercism/go#synchronizing-tests-and-instructions
// Source: exercism/problem-specifications

type testCase struct{ }
`)}

	tidyFiles(code, nil)

	want := "package main\n\n// Source: exercism/problem-specifications\n\ntype testCase struct{ }\n"
	if got := string(code[name]); got != want {
		t.Fatalf("tests:\n%s\nwant:\n%s", got, want)
	}
}

func TestTidyDropsStockComments(t *testing.T) {
	t.Parallel()

	stub := `// This is a "stub" file.  It's a little start on your solution.
// It's not a complete solution though; you have to write some code.

// Package bob should have a package comment that summarizes what it's about.
// https://golang.org/doc/effective_go.html#commentary
package main

// Hey should have a comment documenting it.
func Hey(remark string) string {
	// Write some code here to pass the test suite.
	// Then remove all the stock comments.
	// They're here to help you get started but they only clutter a finished solution.
	// If you leave them in, reviewers may protest!
	return "" // TODO: implement
}
`
	want := "package main\n\nfunc Hey(remark string) string {\n\treturn \"\" // TODO: implement\n}\n"

	if got := string(tidy([]byte(stub))); got != want {
		t.Fatalf("tidy:\n%s\nwant:\n%s", got, want)
	}
}
