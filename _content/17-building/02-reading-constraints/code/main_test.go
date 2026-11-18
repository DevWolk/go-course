package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

var (
	linux   = Target{GOOS: "linux", GOARCH: "amd64"}
	linux32 = Target{GOOS: "linux", GOARCH: "386"}
	mac     = Target{GOOS: "darwin", GOARCH: "arm64"}
	windows = Target{GOOS: "windows", GOARCH: "amd64"}
	freebsd = Target{GOOS: "freebsd", GOARCH: "amd64"}
)

func withTags(t Target, tags ...string) Target {
	t.Tags = tags
	return t
}

func TestBuilds(t *testing.T) {
	tests := []struct {
		name   string
		src    string
		target Target
		want   bool
		hint   string // shown when the result is wrong
	}{
		{name: "no constraint", src: "package main\n", target: windows, want: true},
		{name: "GOOS matches", src: "//go:build linux\n\npackage main\n", target: linux, want: true},
		{
			name: "GOOS differs", src: "//go:build linux\n\npackage main\n", target: windows, want: false,
			hint: "a tag is true only when it is the GOOS, the GOARCH, unix on a Unix-like GOOS, or one of t.Tags",
		},
		{name: "negation", src: "//go:build !windows\n\npackage main\n", target: mac, want: true},
		{name: "negation fails", src: "//go:build !windows\n\npackage main\n", target: windows, want: false},
		{name: "GOOS and GOARCH", src: "//go:build linux && arm64\n\npackage main\n", target: linux, want: false},
		{name: "parentheses", src: "//go:build (linux || darwin) && !386\n\npackage main\n", target: mac, want: true},
		{name: "parentheses, excluded arch", src: "//go:build (linux || darwin) && !386\n\npackage main\n", target: linux32, want: false},
		{name: "unix on Linux", src: "//go:build unix\n\npackage main\n", target: linux, want: true, hint: "unix is true when unixOS[t.GOOS] is"},
		{name: "unix on FreeBSD", src: "//go:build unix\n\npackage main\n", target: freebsd, want: true, hint: "unix is true when unixOS[t.GOOS] is"},
		{name: "unix on Windows", src: "//go:build unix\n\npackage main\n", target: windows, want: false},
		{name: "custom tag not set", src: "//go:build debug\n\npackage main\n", target: linux, want: false},
		{name: "custom tag set", src: "//go:build debug\n\npackage main\n", target: withTags(linux, "debug"), want: true, hint: "tags from t.Tags are true"},
		{
			name: "two custom tags", src: "//go:build debug && !production\n\npackage main\n",
			target: withTags(linux, "debug", "production"), want: false,
		},
		{name: "ignore", src: "//go:build ignore\n\npackage main\n", target: linux, want: false},
		{
			name: "after other comments", src: "// Copyright 2026 The Authors.\n\n// Tracing for debug builds.\n//go:build debug\n\npackage main\n",
			target: linux, want: false,
			hint: "the header may start with other comments and blank lines; keep looking until a line that is not a comment",
		},
		{
			name: "indented line", src: "  //go:build windows\n\npackage main\n", target: linux, want: false,
			hint: "trim spaces before you look at a line",
		},
		{
			name: "text after the package clause", src: "package main\n\nconst doc = `\n//go:build windows\n`\n", target: linux, want: true,
			hint: "only the header counts: stop at the first line that is neither blank nor a // comment",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Builds(tt.src, tt.target)
			if err != nil {
				t.Fatalf("Builds(%s, %v) returned the error %q; want %v, nil", quote(tt.src), tt.target, err, tt.want)
			}

			if got != tt.want {
				msg := fmt.Sprintf("Builds(%s, %v) = %v; want %v", quote(tt.src), tt.target, got, tt.want)
				if tt.hint != "" {
					msg += ". Hint: " + tt.hint
				}

				t.Error(msg)
			}
		})
	}
}

func TestBuildsErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		hint string
	}{
		{
			name: "does not parse", src: "//go:build linux &&\n\npackage main\n",
			hint: "return the error from constraint.Parse",
		},
		{
			name: "two lines", src: "//go:build linux\n//go:build amd64\n\npackage main\n",
			hint: "a file may have only one //go:build line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Builds(tt.src, linux)
			if err == nil {
				t.Errorf("Builds(%s, %v) = %v, nil; want an error. Hint: %s", quote(tt.src), linux, got, tt.hint)
			}
		})
	}
}

// quote shows a source file on one line.
func quote(s string) string { return strconv.Quote(strings.TrimSuffix(s, "\n")) }
