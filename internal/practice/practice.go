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
// A passing check completes an exercise, once the learner has changed the
// code of a refactoring exercise, whose starting code passes already; any
// run completes an example, because running it is the point and some
// examples fail on purpose.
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
		run = func(ctx context.Context, dir string) (runner.Result, error) { return r.Test(ctx, dir, l.Race) }
	}

	res, err := run(ctx, dir)
	if err != nil {
		return Outcome{}, err
	}

	out := Outcome{Result: res}

	done, err := completes(store, l, check, res)
	if err != nil {
		return Outcome{}, err
	}

	if done {
		if err := store.MarkDone(l.ID, time.Now()); err != nil {
			return Outcome{}, err
		}

		out.Done = true
	}

	return out, nil
}

// completes reports whether a run or check with result res completes the
// lesson.
func completes(store *workspace.Store, l *content.Lesson, check bool, res runner.Result) (bool, error) {
	switch {
	case !check:
		return l.Kind == content.KindExample, nil
	case !res.Passed:
		return false, nil
	case l.Expect == content.ExpectTestsPass:
		return changed(store, l)
	default:
		return true, nil
	}
}

// changed reports whether an editable file in the workspace differs from the
// lesson's starting code.
func changed(store *workspace.Store, l *content.Lesson) (bool, error) {
	files, err := store.Files(l)
	if err != nil {
		return false, err
	}

	for i, f := range files {
		if f.Editable && f.Content != string(l.Files[i].Data) {
			return true, nil
		}
	}

	return false, nil
}
