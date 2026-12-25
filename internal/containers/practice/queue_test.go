package practice

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/ship/runner"
)

// settle is long enough for a run that should not start or end to do so.
const settle = 50 * time.Millisecond

func TestQueueRunsALessonOnceAtATimeAndPastItsRequest(t *testing.T) {
	t.Parallel()

	q := NewQueue()
	request, leave := context.WithCancel(t.Context())
	started, result := make(chan struct{}), make(chan error)

	go func() {
		_, err := q.do(request, "intro/loop", func(ctx context.Context) (Outcome, error) {
			close(started)
			<-ctx.Done()

			return Outcome{}, ctx.Err()
		})
		result <- err
	}()

	<-started

	unreachable := func(context.Context) (Outcome, error) {
		t.Error("the queue started a run it should refuse")

		return Outcome{}, nil
	}

	if _, err := q.do(t.Context(), "intro/loop", unreachable); !errors.Is(err, ErrRunning) {
		t.Errorf("the same lesson again: %v, want ErrRunning", err)
	}

	if _, err := q.do(t.Context(), "intro/other", func(context.Context) (Outcome, error) {
		return Outcome{Done: true}, nil
	}); err != nil {
		t.Errorf("another lesson: %v", err)
	}

	leave() // the page reloads

	select {
	case err := <-result:
		t.Fatalf("the run ended with its request: %v", err)
	case <-time.After(settle):
	}

	go q.Close()

	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Errorf("closing the queue: %v, want the run cancelled", err)
	}

	q.Close()

	if _, err := q.do(t.Context(), "intro/loop", unreachable); !errors.Is(err, ErrStopping) {
		t.Errorf("after Close: %v, want ErrStopping", err)
	}
}

func TestQueueLimitsTheRuns(t *testing.T) {
	t.Parallel()

	q := NewQueue()
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan error)
	run := func(context.Context) (Outcome, error) {
		started <- struct{}{}

		<-release

		return Outcome{}, nil
	}

	for _, id := range []string{"a", "b", "c"} {
		go func() {
			_, err := q.do(t.Context(), id, run)
			finished <- err
		}()
	}

	<-started
	<-started

	select {
	case <-started:
		t.Fatal("a third lesson started next to two others")
	case <-time.After(settle):
	}

	gone, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := q.do(gone, "d", run); !errors.Is(err, context.Canceled) {
		t.Errorf("a lesson that waits for a page that is gone: %v, want it not started", err)
	}

	close(release)
	<-started // the third, now that there is room

	for range 3 {
		if err := <-finished; err != nil {
			t.Error(err)
		}
	}
}

func TestAFullQueueStillRefusesWhatCannotRun(t *testing.T) {
	t.Parallel()

	q := NewQueue()
	for range maxRuns {
		q.slots <- struct{}{}
	}

	text := &content.Lesson{ID: "intro/read", Kind: content.KindText}
	do := New(content.NewCourse("Test", &content.Chapter{Lessons: []*content.Lesson{text}}), nil, nil, runner.Runner{}).Through(q)

	ctx, cancel := context.WithTimeout(t.Context(), settle)
	defer cancel()

	if _, err := do.Check.Run(ctx, "no/such"); !errors.Is(err, content.ErrNoLesson) {
		t.Errorf("an unknown lesson: %v, want ErrNoLesson", err)
	}

	if _, err := do.Run.Run(ctx, text.ID); !errors.Is(err, content.ErrNoCode) {
		t.Errorf("a text lesson: %v, want ErrNoCode", err)
	}
}
