// Package workspace keeps the learner's copy of each lesson's code and the
// course progress on disk, so the browser, the CLI and any editor work on the
// same files.
package workspace

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sync"
	"time"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/content"
)

// GoMod returns the go.mod written into every lesson directory, so the
// lesson builds as its own module at the Go version the course targets.
func GoMod() string { return "module lesson\n\ngo " + course.GoLanguage() + "\n" }

// ErrReadOnly is returned when a write targets a file the learner may not edit.
var ErrReadOnly = errors.New("file is read-only")

// Store is the workspace root.
type Store struct {
	root string
	mu   sync.Mutex
}

// DefaultRoot returns gocourse under the user's configuration directory.
func DefaultRoot() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "gocourse"), nil
}

// Open creates the workspace root if needed.
func Open(root string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(root, "lessons"), 0o700); err != nil {
		return nil, err
	}

	return &Store{root: root}, nil
}

// Dir returns the learner's directory for a lesson.
func (s *Store) Dir(l *content.Lesson) string {
	return filepath.Join(s.root, "lessons", filepath.FromSlash(l.ID))
}

// FileState is one file as the learner currently has it.
type FileState struct {
	Name     string `json:"name"`
	Content  string `json:"content"`
	Editable bool   `json:"editable"`
}

// Prepare makes the lesson directory buildable: go.mod, current read-only
// files, and editable files that do not exist yet. Existing edits are kept.
func (s *Store) Prepare(l *content.Lesson) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := s.Dir(l)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()

	if err := writeFile(root, "go.mod", []byte(GoMod())); err != nil {
		return "", err
	}

	for _, f := range l.Files {
		if f.Editable {
			if _, err := root.Stat(f.Name); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return "", err
			}
		}

		if err := writeFile(root, f.Name, f.Data); err != nil {
			return "", err
		}
	}

	return dir, nil
}

// Files returns the lesson's files as they are in the workspace.
func (s *Store) Files(l *content.Lesson) ([]FileState, error) {
	dir, err := s.Prepare(l)
	if err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	files := make([]FileState, 0, len(l.Files))

	for _, f := range l.Files {
		data, err := root.ReadFile(f.Name)
		if err != nil {
			return nil, err
		}

		files = append(files, FileState{Name: f.Name, Content: string(data), Editable: f.Editable})
	}

	return files, nil
}

// Save replaces an editable file.
func (s *Store) Save(l *content.Lesson, name string, data []byte) error {
	if !slices.ContainsFunc(l.Files, func(f content.File) bool { return f.Name == name && f.Editable }) {
		return fmt.Errorf("%s: %w", name, ErrReadOnly)
	}

	dir, err := s.Prepare(l)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return writeIn(dir, name, data)
}

// Reset restores the editable files to the lesson's starting code.
func (s *Store) Reset(l *content.Lesson) error {
	dir, err := s.Prepare(l)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, f := range l.Files {
		if f.Editable {
			if err := writeIn(dir, f.Name, f.Data); err != nil {
				return err
			}
		}
	}

	return nil
}

// Status is a lesson's progress.
type Status struct {
	Done bool      `json:"done"`
	At   time.Time `json:"at"`
}

// Progress returns the status of every lesson the learner has completed.
func (s *Store) Progress() (map[string]Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.readProgress()
}

// MarkDone records a completed lesson.
func (s *Store) MarkDone(id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.readProgress()
	if err != nil {
		return err
	}

	if p[id].Done {
		return nil
	}

	p[id] = Status{Done: true, At: at.UTC()}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}

	return writeIn(s.root, "progress.json", append(data, '\n'))
}

func (s *Store) readProgress() (map[string]Status, error) {
	p := map[string]Status{}

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	data, err := root.ReadFile("progress.json")
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("progress.json: %w", err)
	}

	return p, nil
}

func writeIn(dir, name string, data []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	return writeFile(root, name, data)
}

// writeFile replaces name (slash-separated, inside root) atomically with
// private permissions. os.Root refuses names that leave the directory.
func writeFile(root *os.Root, name string, data []byte) error {
	if dir := path.Dir(name); dir != "." {
		if err := root.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}

	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}

	tmp := path.Join(path.Dir(name), "."+path.Base(name)+"."+hex.EncodeToString(suffix))

	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	defer func() { _ = root.Remove(tmp) }() // gone after a successful rename

	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return root.Rename(tmp, name)
}
