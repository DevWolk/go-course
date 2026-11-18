// Package course embeds the course content shipped with the gocourse binary.
//
// The content lives in _content so the go tool ignores the lesson code in it:
// each lesson builds as its own module in the learner's workspace.
package course

import (
	"embed"
	"io/fs"
)

//go:embed all:_content
var embedded embed.FS

// Content returns the course content: course.json, chapters and lessons.
func Content() fs.FS {
	sub, err := fs.Sub(embedded, "_content")
	if err != nil {
		panic(err) // the directory is embedded at build time
	}

	return sub
}
