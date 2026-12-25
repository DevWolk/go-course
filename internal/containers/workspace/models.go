// Package workspace keeps the learner's copy of each lesson's code on disk, so
// that the browser, the command line and any editor work on the same files.
package workspace

import (
	"crypto/sha256"
	"encoding/hex"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/ship/fault"
)

// GoMod returns the go.mod written into every lesson directory, so the
// lesson builds as its own module at the Go version the course targets.
func GoMod() string { return "module lesson\n\ngo " + course.GoLanguage() + "\n" }

// ErrReadOnly is returned when a write targets a file the learner may not edit.
var ErrReadOnly = fault.New(fault.Forbidden, "file is read-only")

// File is one file of a lesson as the learner currently has it.
type File struct {
	Name     string `json:"name"`
	Content  string `json:"content"`
	Editable bool   `json:"editable"`
	// Version identifies the content, for a save that must not overwrite
	// a change made elsewhere since it was read.
	Version string `json:"version"`
}

// Version identifies a file's content.
func Version(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:16])
}

// ConflictError is returned by Save when the file changed since the
// version the caller read. It holds the file as it is now.
type ConflictError struct {
	Content string
	Version string
}

func (e *ConflictError) Error() string { return "the file changed since it was read" }
