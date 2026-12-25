// Package cli adapts running, checking and watching a lesson to terminal
// commands.
package cli

import (
	"context"
	"errors"
	"time"

	"github.com/DevWolk/go-course/internal/containers/practice"
	"github.com/DevWolk/go-course/internal/ship/clix"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

// Command runs the practice actions from a terminal.
type Command struct {
	Actions practice.Actions
	Out     *clix.Printer
	ErrOut  *clix.Printer
}

// Run runs the lesson's program and prints its output.
func (c Command) Run(ctx context.Context, id string) error {
	out, err := c.Actions.Run.Run(ctx, id)
	if err != nil {
		return err
	}

	c.Out.Printf("%s", out.Output)

	switch {
	case out.OnPurpose && out.BuildFailed:
		c.Out.Printf("the code does not build, as this lesson expects\n")
	case out.OnPurpose:
		c.Out.Printf("exit status %d, as this lesson expects\n", out.ExitCode)
	case !out.BuildFailed && !out.TimedOut && out.ExitCode != 0:
		c.Out.Printf("exit status %d\n", out.ExitCode)
	}

	if !out.Passed && !out.OnPurpose {
		return clix.ErrFailed
	}

	return nil
}

// Check runs the exercise's tests and prints each result.
func (c Command) Check(ctx context.Context, id string) error {
	out, err := c.Actions.Check.Run(ctx, id)
	if err != nil {
		return err
	}

	c.Out.Printf("%s", out.Output)
	c.printTests(out.Tests)

	if !out.Passed {
		return clix.ErrFailed
	}

	return nil
}

func (c Command) printTests(tests []runner.TestResult) {
	for _, t := range tests {
		state := "FAIL"

		switch {
		case t.Passed:
			state = "ok  "
		case t.Skipped:
			state = "skip"
		}

		c.Out.Printf("%s %s\n", state, t.Name)

		if !t.Passed {
			c.Out.Printf("%s", t.Output)
		}
	}
}

// Watch checks an exercise, or runs an example, now and again after every
// change to the learner's files, until ctx ends.
func (c Command) Watch(ctx context.Context, id string) error {
	w, err := c.Actions.Watch.Run(ctx, id)
	if err != nil {
		return err
	}

	c.ErrOut.Printf("Watching %s. Edit the files and save; press Ctrl+C to stop.\n", w.Dir)

	what, attempt := "run", c.Run
	if w.Check {
		what, attempt = "check", c.Check
	}

	for range w.Changes {
		c.Out.Printf("\n--- %s %s at %s\n", what, id, time.Now().Format(time.TimeOnly))

		err := attempt(ctx, id)

		switch {
		case err != nil && !errors.Is(err, clix.ErrFailed):
			c.ErrOut.Printf("gocourse: %s: %v\n", id, err)
		case err == nil && w.Check:
			c.Out.Printf("All tests pass.\n")

			if w.Next != nil {
				c.Out.Printf("Next lesson: %s (%s)\n", w.Next.ID, w.Next.Title)
			}
		}
	}

	return nil
}
