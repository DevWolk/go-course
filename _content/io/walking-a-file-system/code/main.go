package main

import (
	"embed"
	"fmt"
	"io/fs"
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
	// TODO: walk fsys with fs.WalkDir and fill in the summary.
	return Summary{}, nil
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
