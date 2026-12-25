package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/ship/hostfile"
)

// Store keeps the files under one root, a directory for each lesson.
type Store struct {
	root string
	mu   sync.Mutex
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

// startFile holds, in each lesson directory, the version of every lesson file
// as the course wrote it. A file that still has that version was not changed
// by the learner, so a newer lesson may replace or remove it.
const startFile = ".start.json"

// Prepare makes the lesson directory buildable: go.mod, current read-only
// files, and the starting code in every editable file the learner has not
// changed. Edits are kept.
func (s *Store) Prepare(l *content.Lesson) (string, error) { return s.prepare(l, purpose{}) }

// purpose says what a lesson directory is prepared for, when that changes
// which files are the learner's.
type purpose struct {
	saving string // the file about to be saved: the edit is of the version that is there
	reset  bool   // no file is
}

func (s *Store) prepare(l *content.Lesson, why purpose) (string, error) {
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

	if err := hostfile.Write(root, "go.mod", []byte(GoMod())); err != nil {
		return "", err
	}

	if err := writeLesson(root, l, why); err != nil {
		return "", err
	}

	return dir, nil
}

// writeLesson brings the lesson's files in root up to date and records what
// the course wrote in startFile.
func writeLesson(root *os.Root, l *content.Lesson, why purpose) error {
	start := map[string]string{}
	if err := hostfile.ReadJSON(root, startFile, &start); err != nil {
		return err
	}

	written := map[string]string{}

	for _, f := range l.Files {
		current, exists, err := fileVersion(root, f.Name)
		if err != nil {
			return err
		}

		written[f.Name] = Version(f.Data)

		switch {
		case exists && current == written[f.Name]: // up to date; a write would wake watch
		case exists && f.Editable && !why.reset && (f.Name == why.saving || current != start[f.Name]):
			written[f.Name] = start[f.Name] // the learner's
		default:
			if err := hostfile.Write(root, f.Name, f.Data); err != nil {
				return err
			}
		}
	}

	if err := removeOld(root, start, written); err != nil {
		return err
	}

	if maps.Equal(start, written) {
		return nil
	}

	return hostfile.WriteJSON(root, startFile, written)
}

// removeOld removes the files that the course wrote and the lesson no longer
// has: they would be built with the current ones. A file the learner changed
// stays, and stays recorded in written.
func removeOld(root *os.Root, start, written map[string]string) error {
	for name, version := range start {
		if _, ok := written[name]; ok {
			continue
		}

		current, exists, err := fileVersion(root, name)
		if err != nil {
			return err
		}

		switch {
		case !exists:
		case current == version:
			if err := root.Remove(name); err != nil {
				return err
			}
		default:
			written[name] = version
		}
	}

	return nil
}

// fileVersion returns the version of the file name in root, if it exists.
func fileVersion(root *os.Root, name string) (version string, exists bool, err error) {
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}

	if err != nil {
		return "", false, err
	}

	return Version(data), true, nil
}

// Files returns the lesson's files as they are in the workspace.
func (s *Store) Files(l *content.Lesson) ([]File, error) {
	dir, err := s.Prepare(l)
	if err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	files := make([]File, 0, len(l.Files))

	for _, f := range l.Files {
		data, err := root.ReadFile(f.Name)
		if err != nil {
			return nil, err
		}

		files = append(files, File{Name: f.Name, Content: string(data), Editable: f.Editable, Version: Version(data)})
	}

	return files, nil
}

// Save replaces an editable file if its content is still base, the version the
// caller read, or in any case when base is empty, and returns the new version.
// Another process, such as the learner's editor, may have changed the file
// since; then it returns a *ConflictError and leaves the file.
func (s *Store) Save(l *content.Lesson, name string, data []byte, base string) (string, error) {
	if !slices.ContainsFunc(l.Files, func(f content.File) bool { return f.Name == name && f.Editable }) {
		return "", fmt.Errorf("%s: %w", name, ErrReadOnly)
	}

	dir, err := s.prepare(l, purpose{saving: name})
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()

	if base != "" {
		current, err := root.ReadFile(name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}

		if v := Version(current); v != base {
			return "", &ConflictError{Content: string(current), Version: v}
		}
	}

	if err := hostfile.Write(root, name, data); err != nil {
		return "", err
	}

	return Version(data), nil
}

// Reset restores the editable files to the lesson's starting code.
func (s *Store) Reset(l *content.Lesson) error {
	_, err := s.prepare(l, purpose{reset: true})

	return err
}

// Fingerprint summarises the size and modification time of the learner's
// files, to notice an edit made elsewhere. A missing file counts as a change,
// not an error.
func (s *Store) Fingerprint(l *content.Lesson) string {
	var b strings.Builder

	for _, f := range l.Files {
		if !f.Editable {
			continue
		}

		info, err := os.Stat(filepath.Join(s.Dir(l), f.Name))
		if err != nil {
			fmt.Fprintf(&b, "%s:missing;", f.Name)
			continue
		}

		fmt.Fprintf(&b, "%s:%d:%d;", f.Name, info.Size(), info.ModTime().UnixNano())
	}

	return b.String()
}
