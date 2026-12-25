package practice

import (
	"context"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/progress"
	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

// Actions is what a learner can do with the code of a lesson.
type Actions struct {
	Run   RunAction
	Check CheckAction
	Watch WatchAction
}

// New returns the actions that run code with r.
func New(c *content.Course, files *workspace.Store, done *progress.Store, r runner.Runner) Actions {
	return newActions(bench{course: c, files: files, progress: done, runner: r})
}

func newActions(b bench) Actions {
	return Actions{Run: RunAction{b}, Check: CheckAction{b}, Watch: WatchAction{b}}
}

// Through returns the same actions with their runs held back by q, for an
// interface that serves many requests at once.
func (a Actions) Through(q *Queue) Actions {
	b := a.Run.bench
	b.queue = q

	return newActions(b)
}

// RunAction runs the lesson's program.
type RunAction struct{ bench bench }

// Run runs the learner's code. Any run completes an example, because running
// it is the point and some examples fail on purpose.
func (a RunAction) Run(ctx context.Context, id string) (Outcome, error) {
	l, err := a.bench.course.LessonWithCode(id)
	if err != nil {
		return Outcome{}, err
	}

	completes := func(runner.Result) (bool, error) { return l.Kind == content.KindExample, nil }

	out, err := a.bench.attempt(ctx, l, a.bench.runner.Run, completes)
	out.OnPurpose = failedOnPurpose(l, out.Result)

	return out, err
}

// CheckAction runs the tests of an exercise.
type CheckAction struct{ bench bench }

// Run tests the learner's code. A passing check completes the exercise, once
// the learner has changed the code of a refactoring exercise, whose starting
// code passes already.
func (a CheckAction) Run(ctx context.Context, id string) (Outcome, error) {
	l, err := a.bench.course.LessonWithCode(id)
	if err != nil {
		return Outcome{}, err
	}

	if l.Kind != content.KindExercise {
		return Outcome{}, ErrNotExercise
	}

	test := func(ctx context.Context, dir string) (runner.Result, error) {
		return a.bench.runner.Test(ctx, dir, l.Race)
	}
	completes := func(res runner.Result) (bool, error) {
		if res.Passed && l.Expect == content.ExpectTestsPass {
			return changed(a.bench.files, l)
		}

		return res.Passed, nil
	}

	return a.bench.attempt(ctx, l, test, completes)
}

// WatchAction follows the files of a lesson, for learners who prefer their
// own editor.
type WatchAction struct{ bench bench }

// Run prepares the lesson and returns how to follow it until ctx ends.
func (a WatchAction) Run(ctx context.Context, id string) (Watched, error) {
	l, err := a.bench.course.LessonWithCode(id)
	if err != nil {
		return Watched{}, err
	}

	dir, err := a.bench.files.Prepare(l)
	if err != nil {
		return Watched{}, err
	}

	_, next := a.bench.course.Neighbours(id)

	return Watched{Dir: dir, Check: l.Kind == content.KindExercise, Next: next, Changes: changes(ctx, a.bench.files, l)}, nil
}
