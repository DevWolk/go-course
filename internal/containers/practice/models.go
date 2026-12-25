// Package practice runs or checks a lesson in the learner's workspace and
// records progress. Every interface goes through its actions, so a lesson with
// code is completed the same way everywhere.
package practice

import (
	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/ship/fault"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

// ErrNotExercise is returned when a lesson without tests is checked.
var ErrNotExercise = fault.New(fault.Invalid, "this lesson is not an exercise; run it instead")

// Outcome is a run or check result and whether it completed the lesson.
type Outcome struct {
	runner.Result

	Done bool `json:"done"`
	// OnPurpose is set when an example failed in the way its lesson shows,
	// with a panic for instance. The web page tells the learner itself.
	OnPurpose bool `json:"-"`
}

// Watched is a lesson whose files the learner edits in another editor.
type Watched struct {
	Dir   string          // the lesson's directory
	Check bool            // an exercise is checked, an example is run
	Next  *content.Lesson // the lesson after it, if any
	// Changes yields once at the start and after every change to the
	// learner's files, until the context of WatchAction.Run ends.
	Changes func(yield func() bool)
}
