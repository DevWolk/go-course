package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Errors that resolve returns.
var (
	ErrNotFound    = errors.New("not found")
	ErrInvalidPath = errors.New("invalid path")
)

// Dir serves a folder the way a watch serves its storage: names match
// ignoring case, and every access goes through an os.Root, so no path can
// leave the folder, not through ".." and not through a symbolic link.
type Dir struct {
	root *os.Root
}

// OpenDir opens the folder at path.
func OpenDir(path string) (*Dir, error) {
	r, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}

	return &Dir{root: r}, nil
}

// Close releases the folder.
func (d *Dir) Close() error { return d.root.Close() }

// resolve maps a device path such as "garmin\settings\SETTINGS.FIT" to the
// path of the existing entry relative to the root, spelled as it is on disk.
// With create set, the last element may be missing; it is then kept as typed.
func (d *Dir) resolve(path string, create bool) (string, error) {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
	cur := "."

	for i, part := range parts {
		if part == "." || part == ".." {
			return "", fmt.Errorf("%w: %q", ErrInvalidPath, path)
		}

		found, err := d.findFold(cur, part)
		if err != nil {
			return "", d.lookupError(cur, err)
		}

		if found == "" {
			if create && i == len(parts)-1 {
				return filepath.Join(cur, part), nil
			}

			return "", ErrNotFound
		}

		cur = filepath.Join(cur, found)
	}

	return cur, nil
}

// findFold returns the entry of dir named name, or else the first entry that
// matches ignoring case, or "" when there is none.
func (d *Dir) findFold(dir, name string) (string, error) {
	f, err := d.root.Open(dir)
	if err != nil {
		return "", err
	}

	entries, err := f.ReadDir(-1)
	if err = errors.Join(err, f.Close()); err != nil {
		return "", err
	}

	fold := ""

	for _, e := range entries {
		if e.Name() == name {
			return name, nil
		}

		if fold == "" && strings.EqualFold(e.Name(), name) {
			fold = e.Name()
		}
	}

	return fold, nil
}

// lookupError keeps absence apart from a folder that could not be read: only
// a missing parent, or one that is a file, means the path does not exist.
func (d *Dir) lookupError(dir string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}

	if st, statErr := d.root.Stat(dir); statErr == nil && !st.IsDir() {
		return ErrNotFound
	}

	return err
}

// Read returns the contents of the file at path.
func (d *Dir) Read(path string) ([]byte, error) {
	p, err := d.resolve(path, false)
	if err != nil {
		return nil, err
	}

	return d.root.ReadFile(p)
}

// Replace writes data to the file at path, creating it if needed. Its
// folder must exist.
func (d *Dir) Replace(path string, data []byte) (err error) {
	p, err := d.resolve(path, true)
	if err != nil {
		return err
	}

	tmp := filepath.Join(filepath.Dir(p), ".tmp-"+rand.Text())

	f, err := d.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	defer func() {
		_ = f.Close() // closed below on success; this releases it on errors

		if rmErr := d.root.Remove(tmp); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
			err = errors.Join(err, rmErr)
		}
	}()

	if _, err := f.Write(data); err != nil {
		return err
	}

	if err := f.Sync(); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return d.root.Rename(tmp, p)
}

func main() {
	tmp, err := os.MkdirTemp("", "device-")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(tmp)

	if err := os.MkdirAll(filepath.Join(tmp, "GARMIN", "NewFiles"), 0o700); err != nil {
		fmt.Println(err)
		return
	}

	d, err := OpenDir(tmp)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer d.Close()

	fmt.Println("replace:", d.Replace(`garmin\newfiles\CHANGE.FIT`, []byte("first")))
	fmt.Println("replace:", d.Replace("GARMIN/NEWFILES/change.fit", []byte("second")))

	data, err := d.Read("Garmin/NewFiles/Change.fit")
	fmt.Printf("read: %q %v\n", data, err)

	_, err = d.Read("GARMIN/../../etc/passwd")
	fmt.Println("escape:", err)

	err = d.Replace("GARMIN/Music/song.mp3", nil)
	fmt.Println("missing folder:", err)

	entries, err := os.ReadDir(filepath.Join(tmp, "GARMIN", "NewFiles"))
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, e := range entries {
		fmt.Println("on disk: GARMIN/NewFiles/" + e.Name())
	}
}
