package practice

import (
	"context"
	"time"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/progress"
	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

// bench is what the actions work with.
type bench struct {
	course   *content.Course
	files    *workspace.Store
	progress *progress.Store
	runner   runner.Runner
	queue    *Queue // nil when the interface serves one request at a time
}

type (
	execute   func(ctx context.Context, dir string) (runner.Result, error)
	completes func(runner.Result) (bool, error)
)

// attempt is the part a run and a check share: it executes the learner's code
// in the workspace, when the queue has room, and records the lesson when the
// result completes it.
func (b bench) attempt(ctx context.Context, l *content.Lesson, execute execute, completes completes) (Outcome, error) {
	if b.queue == nil {
		return b.attemptNow(ctx, l, execute, completes)
	}

	return b.queue.do(ctx, l.ID, func(ctx context.Context) (Outcome, error) {
		return b.attemptNow(ctx, l, execute, completes)
	})
}

func (b bench) attemptNow(ctx context.Context, l *content.Lesson, execute execute, completes completes) (Outcome, error) {
	dir, err := b.files.Prepare(l)
	if err != nil {
		return Outcome{}, err
	}

	res, err := execute(ctx, dir)
	if err != nil {
		return Outcome{}, err
	}

	done, err := completes(res)
	if err != nil {
		return Outcome{}, err
	}

	if done {
		if err := b.progress.Complete(l.ID, time.Now()); err != nil {
			return Outcome{}, err
		}
	}

	return Outcome{Result: res, Done: done}, nil
}

// failedOnPurpose reports whether an example that does not build, or ends with
// an exit status, did what its lesson declares.
func failedOnPurpose(l *content.Lesson, res runner.Result) bool {
	switch {
	case l.Kind != content.KindExample || res.TimedOut:
		return false
	case res.BuildFailed:
		return l.Expect == content.ExpectBuildError
	default:
		return res.ExitCode != 0 && res.ExitCode == l.ExitCode
	}
}

// changed reports whether an editable file in the workspace differs from the
// lesson's starting code.
func changed(files *workspace.Store, l *content.Lesson) (bool, error) {
	current, err := files.Files(l)
	if err != nil {
		return false, err
	}

	for i, f := range current {
		if f.Editable && f.Content != string(l.Files[i].Data) {
			return true, nil
		}
	}

	return false, nil
}
