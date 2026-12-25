package progress_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/DevWolk/go-course/internal/containers/progress"
)

func TestProgressIsRecordedOnce(t *testing.T) {
	t.Parallel()

	s, err := progress.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	if err := s.Complete("intro/first", first); err != nil {
		t.Fatal(err)
	}

	if err := s.Complete("intro/first", first.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	p, err := s.All()
	if err != nil {
		t.Fatal(err)
	}

	if st := p["intro/first"]; !st.Done || !st.At.Equal(first) {
		t.Fatalf("progress = %+v, want done at the first completion", st)
	}
}

func TestProgressKeepsCompletionsFromTwoProcesses(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	// Two stores on one root stand for the web UI and watch: separate
	// processes, so no shared mutex.
	a, err := progress.Open(root)
	if err != nil {
		t.Fatal(err)
	}

	b, err := progress.Open(root)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	for i := range 40 {
		s := a
		if i%2 == 1 {
			s = b
		}

		wg.Go(func() {
			if err := s.Complete(fmt.Sprintf("c/l%d", i), time.Now()); err != nil {
				t.Error(err)
			}
		})
	}

	wg.Wait()

	p, err := a.All()
	if err != nil {
		t.Fatal(err)
	}

	if len(p) != 40 {
		t.Fatalf("progress has %d lessons, want 40", len(p))
	}
}
