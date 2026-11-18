package main

import (
	"fmt"
	"go/build"
	"os"
	"runtime"
	"strings"
)

func main() {
	fmt.Printf("This build is for %s/%s (%s).\n", runtime.GOOS, runtime.GOARCH, platformName)
	fmt.Printf("go build names the program %q.\n", "lesson"+exeSuffix)
	fmt.Println("Debug build:", debugBuild)
	fmt.Println()

	// go/build applies the go command's file selection rules. Ask it which
	// of this lesson's files a build for other targets would compile.
	files := []string{
		"main.go",
		"mode_debug.go", "mode_release.go",
		"platform_darwin.go", "platform_linux.go", "platform_other.go", "platform_windows.go",
	}

	targets := []struct {
		goos, goarch string
		tags         []string
	}{
		{goos: "linux", goarch: "amd64"},
		{goos: "linux", goarch: "amd64", tags: []string{"debug"}},
		{goos: "darwin", goarch: "arm64"},
		{goos: "windows", goarch: "amd64"},
		{goos: "freebsd", goarch: "amd64"},
	}

	for _, t := range targets {
		ctxt := build.Default
		ctxt.GOOS, ctxt.GOARCH, ctxt.BuildTags = t.goos, t.goarch, t.tags

		var used []string

		for _, name := range files {
			ok, err := ctxt.MatchFile(".", name)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}

			if ok {
				used = append(used, name)
			}
		}

		target := t.goos + "/" + t.goarch
		if len(t.tags) > 0 {
			target += " -tags " + strings.Join(t.tags, ",")
		}

		fmt.Printf("%-27s %s\n", target, strings.Join(used, " "))
	}
}
