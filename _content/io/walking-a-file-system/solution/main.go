package main

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Summary describes the files below a directory.
type Summary struct {
	Files   int            // entries that are not directories
	Dirs    int            // directories below root, not counting root itself
	Bytes   int64          // total size of the files
	ByExt   map[string]int // files per extension, such as ".go"; "" for none
	Largest string         // path of the largest file; on a tie, the first one walked
}

// Summarize walks the tree below root in fsys.
//
// It skips every file and directory whose name starts with ".", and
// everything inside such a directory, but never root itself. Paths in the
// result are the paths fs.WalkDir reports, such as "docs/guide.md".
//
// If root does not exist, the error wraps fs.ErrNotExist.
func Summarize(fsys fs.FS, root string) (Summary, error) {
	s := Summary{ByExt: map[string]int{}}

	var largest int64 = -1

	err := fs.WalkDir(fsys, root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // root is missing, or a directory could not be read
		}

		if name == root {
			return nil // root itself: not counted and never skipped
		}

		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir // skip the directory and everything in it
			}

			return nil // skip just this file; SkipDir would skip its siblings too
		}

		if d.IsDir() {
			s.Dirs++

			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		s.Files++
		s.Bytes += info.Size()
		s.ByExt[path.Ext(name)]++

		if info.Size() > largest {
			largest = info.Size()
			s.Largest = name
		}

		return nil
	})
	if err != nil {
		return Summary{}, err
	}

	return s, nil
}

// The files in the sample directory are compiled into the program.
//
//go:embed sample
var sample embed.FS

func main() {
	s, err := Summarize(sample, "sample")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("%d files in %d directories, %d bytes\n", s.Files, s.Dirs, s.Bytes)
	fmt.Println("by extension:", s.ByExt)
	fmt.Println("largest:", s.Largest)
}
