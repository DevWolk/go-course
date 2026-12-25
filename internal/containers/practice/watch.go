package practice

import (
	"context"
	"time"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/workspace"
)

// watchInterval is how often a watched lesson is looked at.
const watchInterval = 500 * time.Millisecond

// changes yields at the start and after every change to the learner's files
// of l, until ctx ends.
func changes(ctx context.Context, files *workspace.Store, l *content.Lesson) func(yield func() bool) {
	return func(yield func() bool) {
		last := ""
		ticker := time.NewTicker(watchInterval)

		defer ticker.Stop()

		for {
			if now := files.Fingerprint(l); now != last {
				last = now

				if !yield() {
					return
				}
			}

			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}
}
