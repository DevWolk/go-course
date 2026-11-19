// Package practice runs or checks a lesson in the learner's workspace and
// records progress. The web UI, the CLI, watch mode and the MCP server all use
// it, so a lesson is completed the same way everywhere.
package practice

import (
	"context"
	"errors"
	"time"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/workspace"
)

// Errors for requests a lesson cannot serve.
var (
	ErrNoCode      = errors.New("this lesson has no code")
	ErrNotExercise = errors.New("this lesson is not an exercise; run it instead")
)

// Outcome is a run or check result and whether it completed the lesson.
type Outcome struct {
	runner.Result

	Done bool `json:"done"`
}

// Do runs the lesson's code, or with check its tests, in the workspace.
// A passing check completes an exercise; any run completes an example,
// because running it is the point and some examples fail on purpose.
func Do(ctx context.Context, store *workspace.Store, r runner.Runner, l *content.Lesson, check bool) (Outcome, error) {
	if !l.HasCode() {
		return Outcome{}, ErrNoCode
	}

	if check && l.Kind != content.KindExercise {
		return Outcome{}, ErrNotExercise
	}

	dir, err := store.Prepare(l)
	if err != nil {
		return Outcome{}, err
	}

	run := r.Run
	if check {
		run = r.Test
	}

	res, err := run(ctx, dir)
	if err != nil {
		return Outcome{}, err
	}

	out := Outcome{Result: res}

	if (check && res.Passed) || (!check && l.Kind == content.KindExample) {
		if err := store.MarkDone(l.ID, time.Now()); err != nil {
			return Outcome{}, err
		}

		out.Done = true
	}

	return out, nil
}
