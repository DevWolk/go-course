// Package progress records which lessons the learner has completed.
package progress

import (
	"errors"
	"io/fs"
	"os"
	"sync"
	"time"

	"github.com/DevWolk/go-course/internal/ship/hostfile"
)

const (
	fileName = "progress.json"
	lockName = "progress.lock"
	// staleLock is how long a lock may live; writing the file takes
	// milliseconds.
	staleLock = 5 * time.Second
)

// Status is a lesson's progress.
type Status struct {
	Done bool      `json:"done"`
	At   time.Time `json:"at"`
}

// Store keeps the progress in one file, which several gocourse processes may
// use at once.
type Store struct {
	root string
	mu   sync.Mutex
}

// Open returns the progress kept in the directory root, which it creates if
// needed.
func Open(root string) (*Store, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}

	return &Store{root: root}, nil
}

// All returns the status of every lesson the learner has completed, by
// lesson ID.
func (s *Store) All() (map[string]Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	return read(root)
}

// Complete records a completed lesson. The first completion stays.
func (s *Store) Complete(id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return err
	}
	defer root.Close()

	if err := lock(root); err != nil {
		return err
	}

	defer func() { _ = root.Remove(lockName) }()

	p, err := read(root)
	if err != nil || p[id].Done {
		return err
	}

	p[id] = Status{Done: true, At: at.UTC()}

	return hostfile.WriteJSON(root, fileName, p)
}

func read(root *os.Root) (map[string]Status, error) {
	p := map[string]Status{}

	return p, hostfile.ReadJSON(root, fileName, &p)
}

// lock takes the lock file, so that another gocourse process, such as watch
// next to the web UI, does not write the progress between this read and
// write. A lock left by a process that died is taken over after staleLock.
func lock(root *os.Root) error {
	for start := time.Now(); ; {
		f, err := root.OpenFile(lockName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return nil
		}

		if !errors.Is(err, fs.ErrExist) {
			return err
		}

		if info, err := root.Stat(lockName); err == nil && time.Since(info.ModTime()) > staleLock {
			_ = root.Remove(lockName)
			continue
		}

		if time.Since(start) > staleLock {
			return errors.New("progress.json: another gocourse process keeps progress.lock")
		}

		time.Sleep(10 * time.Millisecond)
	}
}
