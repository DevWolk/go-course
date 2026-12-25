// Package hostfile reads and writes the course's files on the learner's disk.
// Every name is relative to an os.Root, which refuses one that leaves it.
package hostfile

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
)

// Write replaces name (slash-separated, inside root) atomically with private
// permissions, and creates its directory if needed.
func Write(root *os.Root, name string, data []byte) error {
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

// ReadJSON decodes the file name into v and leaves v alone when there is no
// such file.
func ReadJSON(root *os.Root, name string, v any) error {
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	return nil
}

// WriteJSON replaces the file name with v, indented.
func WriteJSON(root *os.Root, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	return Write(root, name, append(data, '\n'))
}
