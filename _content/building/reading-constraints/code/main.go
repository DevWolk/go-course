package main

import "fmt"

// Target is what a build is for.
type Target struct {
	GOOS   string
	GOARCH string
	Tags   []string // tags passed with -tags
}

func (t Target) String() string {
	s := t.GOOS + "/" + t.GOARCH
	if len(t.Tags) > 0 {
		s += fmt.Sprintf(" -tags %v", t.Tags)
	}

	return s
}

// unixOS holds the GOOS values for which the unix tag is true, as the go
// command defines them.
var unixOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true,
	"freebsd": true, "hurd": true, "illumos": true, "ios": true,
	"linux": true, "netbsd": true, "openbsd": true, "solaris": true,
}

// Builds reports whether a build for t compiles the Go file src, judging by
// its //go:build line only (the file name is not considered).
//
// The line counts only in the file's header: the blank lines and // comments
// before the first other line, which is normally the package clause. A file
// without one builds for every target. More than one //go:build line in the
// header, or a line that does not parse, is an error.
//
// These tags are true: t.GOOS, t.GOARCH, "unix" when unixOS[t.GOOS], and every
// tag in t.Tags.
func Builds(src string, t Target) (bool, error) {
	// TODO: find the //go:build line in the header, parse it with
	// constraint.Parse from go/build/constraint, and evaluate it.
	return true, nil
}

func main() {
	files := map[string]string{
		"term_unix.go":    "//go:build unix\n\npackage main\n",
		"term_windows.go": "//go:build windows\n\npackage main\n",
		"trace.go":        "// Tracing for debug builds.\n\n//go:build debug && !race\n\npackage main\n",
	}

	targets := []Target{
		{GOOS: "linux", GOARCH: "amd64"},
		{GOOS: "windows", GOARCH: "arm64"},
		{GOOS: "darwin", GOARCH: "arm64", Tags: []string{"debug"}},
	}

	for _, name := range []string{"term_unix.go", "term_windows.go", "trace.go"} {
		for _, t := range targets {
			ok, err := Builds(files[name], t)
			fmt.Printf("%-16s %-32s %v %v\n", name, t, ok, err)
		}
	}
}
