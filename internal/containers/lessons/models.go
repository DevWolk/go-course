// Package lessons is the course as the learner reads it: the outline with
// progress, one page per lesson, and the solutions.
package lessons

import (
	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/progress"
	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/fault"
)

// Errors for requests a lesson cannot serve.
var (
	ErrNoSolution = fault.New(fault.NotFound, "this lesson has no solution")
	ErrNotText    = fault.New(fault.Invalid, "run or check the code to complete this lesson")
)

// Outline is the course with the learner's progress, by lesson ID.
type Outline struct {
	Title    string                     `json:"title"`
	Chapters []*content.Chapter         `json:"chapters"`
	Progress map[string]progress.Status `json:"progress"`
	GoMod    string                     `json:"goMod"`
}

// File is a file on a page, as the learner currently has it. The adapters of
// this container know it by this name, because they do not import workspace.
type File = workspace.File

// Page is a lesson as the learner has it open.
type Page struct {
	*content.Lesson

	Files       []File `json:"files"`
	Dir         string `json:"dir,omitempty"`
	HasSolution bool   `json:"hasSolution"`
	Done        bool   `json:"done"`
	Prev        *Ref   `json:"prev,omitempty"`
	Next        *Ref   `json:"next,omitempty"`
}

// Ref names a lesson to go to.
type Ref struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
