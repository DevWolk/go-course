package practice

import (
	"context"
	"sync"

	"github.com/DevWolk/go-course/internal/ship/fault"
)

// Errors for a run that the queue does not start.
var (
	ErrRunning  = fault.New(fault.Conflict, "this lesson is already running")
	ErrStopping = fault.New(fault.Unavailable, "the course server is stopping")
)

// maxRuns is how many lessons run at the same time; each run builds a program.
const maxRuns = 2

// Queue holds back the runs of an interface that serves many requests at
// once; Actions.Through uses it. Lesson code does not stop with its request,
// so that a run finishes and reports even if the page reloads; closing the
// queue stops it.
type Queue struct {
	slots chan struct{}
	busy  sync.Map // lesson ID -> struct{} while it runs

	closing chan struct{}
	mu      sync.Mutex
	closed  bool
	running sync.WaitGroup
}

// NewQueue returns an open queue.
func NewQueue() *Queue {
	return &Queue{slots: make(chan struct{}, maxRuns), closing: make(chan struct{})}
}

// do calls run for the lesson when there is room, with a context that ends
// when the queue closes and not when ctx does. A lesson that runs already is
// refused.
func (q *Queue) do(ctx context.Context, id string, run func(ctx context.Context) (Outcome, error)) (Outcome, error) {
	if _, running := q.busy.LoadOrStore(id, struct{}{}); running {
		return Outcome{}, ErrRunning
	}
	defer q.busy.Delete(id)

	select {
	case q.slots <- struct{}{}:
		defer func() { <-q.slots }()
	case <-ctx.Done():
		return Outcome{}, ctx.Err()
	}

	if !q.begin() {
		return Outcome{}, ErrStopping
	}
	defer q.running.Done()

	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()

	go func() {
		select {
		case <-q.closing:
			cancel()
		case <-ctx.Done():
		}
	}()

	return run(ctx)
}

// begin registers a run, or reports that the queue is closed.
func (q *Queue) begin() bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.closed {
		return false
	}

	q.running.Add(1)

	return true
}

// Close stops the lesson code that is running, waits for it to end and
// refuses further runs. It is safe to call more than once.
func (q *Queue) Close() {
	q.mu.Lock()
	if !q.closed {
		q.closed = true
		close(q.closing)
	}
	q.mu.Unlock()

	q.running.Wait()
}
