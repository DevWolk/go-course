package main

import (
	"strings"
	"testing"
)

func TestSession(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ code, want string }{
		"runs the example":     {"$ go run enums.go \nconnected\nidle", "The program prints:\n\n```\nconnected\nidle\n```\n\n"},
		"shows the exit code":  {"$ go run exit.go\nexit status 3", "```\n$ go run exit.go\nexit status 3\n```\n\n"},
		"ends with a panic":    {"$ go run panic.go\npanic: a problem\nexit status 2", "```\n$ go run panic.go\npanic: a problem\nexit status 2\n```\n\n"},
		"has further commands": {"$ go run a.go\nok\n$ echo $?\n0", "```\n$ go run a.go\nok\n$ echo $?\n0\n```\n\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := session(tc.code); got != tc.want {
				t.Fatalf("session = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseSegsPairsProseWithCode(t *testing.T) {
	t.Parallel()

	src := "// Intro line one\n// line two.\n\npackage main\n\nfunc main() {\n\n\t// Inside main.\n\tx := 1\n\t_ = x\n}\n"

	segs := parseSegs(src)

	want := []seg{
		{docs: "Intro line one\nline two."},
		{code: "package main"},
		{code: "func main() {"},
		{docs: "Inside main.", code: "\tx := 1\n\t_ = x\n}"},
	}

	if len(segs) != len(want) {
		t.Fatalf("segs = %q, want %q", segs, want)
	}

	for i := range want {
		if segs[i] != want[i] {
			t.Errorf("seg %d = %q, want %q", i, segs[i], want[i])
		}
	}
}

func TestMarkdownDocs(t *testing.T) {
	t.Parallel()

	got, err := markdownDocs(`Go supports <a href="https://example.com/r"><em>recursive functions</em></a>; nest under ` + "`<parent>`.")
	if err != nil {
		t.Fatal(err)
	}

	if want := "Go supports [*recursive functions*](https://example.com/r); nest under `<parent>`."; got != want {
		t.Fatalf("markdownDocs = %q, want %q", got, want)
	}

	if _, err := markdownDocs("a <table> here"); err == nil {
		t.Fatal("markdownDocs accepted HTML it does not convert")
	}
}

func TestMergeProgramsKeepsASharedHelperOnce(t *testing.T) {
	t.Parallel()

	helper := "func check(e error) {\n\tif e != nil {\n\t\tpanic(e)\n\t}\n}\n"
	read := &gbeExample{id: "reading-files", name: "Reading Files", source: []byte("package main\n\nimport \"os\"\n\n// Reading needs check.\n" + helper + "\nfunc main() {\n\t_, err := os.ReadFile(\"x\")\n\tcheck(err)\n}\n")}
	write := &gbeExample{id: "writing-files", name: "Writing Files", source: []byte("package main\n\n// Writing needs it too.\n" + helper + "\nfunc main() {\n\tcheck(nil)\n}\n")}

	files, err := mergePrograms([]*gbeExample{read, write})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(files["reading-files.go"]), "func check(") || strings.Contains(string(files["writing-files.go"]), "func check(") {
		t.Fatalf("check should be declared in the first file only:\n%s\n%s", files["reading-files.go"], files["writing-files.go"])
	}

	for name, fn := range map[string]string{"reading-files.go": "func exampleReadingFiles()", "writing-files.go": "func exampleWritingFiles()"} {
		if !strings.Contains(string(files[name]), fn) {
			t.Errorf("%s does not declare %s:\n%s", name, fn, files[name])
		}
	}

	if main := string(files["main.go"]); !strings.Contains(main, "exampleReadingFiles()\n") || strings.Index(main, "exampleReadingFiles()") > strings.Index(main, "exampleWritingFiles()") {
		t.Fatalf("main.go does not run the examples in order:\n%s", main)
	}

	write.source = []byte("package main\n\nfunc check(e error) {}\n\nfunc main() {}\n")
	if _, err := mergePrograms([]*gbeExample{read, write}); err == nil || !strings.Contains(err.Error(), "differently") {
		t.Fatalf("mergePrograms error = %v, want a conflict for two different check functions", err)
	}
}

func TestTextJoinsCodeAndDropsSharedIndentation(t *testing.T) {
	t.Parallel()

	e := &gbeExample{id: "x", goSegs: parseSegs("// Intro.\n\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\n\t// Say it.\n\tfmt.Println(1)\n\tif true {\n\t\tfmt.Println(2)\n\t}\n}\n")}

	got, err := e.text()
	if err != nil {
		t.Fatal(err)
	}

	// The closing brace of main is not indented, so that block keeps its
	// indentation.
	want := "Intro.\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n```\n\nSay it.\n\n```go\n\tfmt.Println(1)\n\tif true {\n\t\tfmt.Println(2)\n\t}\n}\n```\n"
	if got != want {
		t.Fatalf("text =\n%s\nwant\n%s", got, want)
	}
}

func TestDedent(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"\tvar fib func(n int) int":                      "var fib func(n int) int",
		"\tfib = func(n int) int {\n\n\t\treturn n\n\t}": "fib = func(n int) int {\n\n\treturn n\n}",
		"func main() {\n\tx()\n}":                        "func main() {\n\tx()\n}",
		"    a\n  b":                                     "  a\nb",
	} {
		if got := dedent(in); got != want {
			t.Errorf("dedent(%q) = %q, want %q", in, got, want)
		}
	}
}
