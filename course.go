// Package course embeds the course content shipped with the gocourse binary.
//
// The content lives in _content so the go tool ignores the lesson code in it:
// each lesson builds as its own module in the learner's workspace.
package course

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed all:_content
var embedded embed.FS

// The Go release the course targets is written in .go-version and nowhere
// else: the Docker image, go.mod, the lessons' go.mod and README follow it.
//
//go:embed .go-version
var goVersion string

// GoVersion returns the Go release the course targets, such as "1.27.4".
func GoVersion() string { return strings.TrimSpace(goVersion) }

// GoLanguage returns the language version of the lessons, such as "1.27".
func GoLanguage() string {
	v := GoVersion()
	if i := strings.LastIndexByte(v, '.'); strings.Count(v, ".") == 2 {
		return v[:i]
	}

	return v
}

// Content returns the course content: course.json, chapters and lessons.
func Content() fs.FS {
	sub, err := fs.Sub(embedded, "_content")
	if err != nil {
		panic(err) // the directory is embedded at build time
	}

	return sub
}
