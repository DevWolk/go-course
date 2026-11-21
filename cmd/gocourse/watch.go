package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/workspace"
)

// watchInterval is how often watch looks at the learner's files.
const watchInterval = 500 * time.Millisecond

// watch checks an exercise, or runs an example, now and again after every
// change to the learner's files, until ctx ends. next is the lesson after l,
// if any.
func watch(ctx context.Context, l, next *content.Lesson, store *workspace.Store, dir string, out, errOut *console) int {
	check := l.Kind == content.KindExercise

	errOut.printf("Watching %s. Edit the files and save; press Ctrl+C to stop.\n", dir)

	last := ""
	ticker := time.NewTicker(watchInterval)

	defer ticker.Stop()

	for {
		if now := fingerprint(dir, l); now != last {
			last = now

			out.printf("\n--- %s %s at %s\n", map[bool]string{false: "run", true: "check"}[check], l.ID, time.Now().Format(time.TimeOnly))

			if code := runLesson(ctx, check, l, store, out, errOut); code == 0 && check {
				out.printf("All tests pass.\n")

				if next != nil {
					out.printf("Next lesson: %s (%s)\n", next.ID, next.Title)
				}
			}
		}

		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
		}
	}
}

// fingerprint summarises the size and modification time of the lesson's
// editable files. A missing file counts as a change, not an error.
func fingerprint(dir string, l *content.Lesson) string {
	var b strings.Builder

	for _, f := range l.Files {
		if !f.Editable {
			continue
		}

		info, err := os.Stat(filepath.Join(dir, f.Name))
		if err != nil {
			fmt.Fprintf(&b, "%s:missing;", f.Name)
			continue
		}

		fmt.Fprintf(&b, "%s:%d:%d;", f.Name, info.Size(), info.ModTime().UnixNano())
	}

	return b.String()
}
