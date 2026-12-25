package main

import (
	"errors"
	"io/fs"
	"maps"
	"testing"
	"testing/fstest"
)

// project is an in-memory file system. MapFS creates the parent directories
// of every file by itself; "empty" is a directory with nothing in it.
var project = fstest.MapFS{
	"Makefile":             {Data: []byte("all:\n")},            // 5 bytes
	"README.md":            {Data: []byte("# hi\n")},            // 5 bytes
	"go.mod":               {Data: []byte("module x\n")},        // 9 bytes
	"main.go":              {Data: []byte("package main\n")},    // 13 bytes
	"docs/.draft.md":       {Data: make([]byte, 1000)},          // hidden file
	"docs/guide.md":        {Data: make([]byte, 100)},           // 100 bytes
	"internal/a/a.go":      {Data: make([]byte, 100)},           // 100 bytes, walked after docs/guide.md
	"internal/a/a_test.go": {Data: make([]byte, 40)},            // 40 bytes
	".git/config":          {Data: make([]byte, 500)},           // in a hidden directory
	".git/objects/ab":      {Data: make([]byte, 700)},           // in a hidden directory
	"empty":                {Mode: fs.ModeDir | 0o755},          // an empty directory
	"internal/.cache/x.go": {Data: []byte("package cache\n\n")}, // in a hidden directory
}

func TestSummarize(t *testing.T) {
	tests := []struct {
		name string
		root string
		want Summary
		hint string
	}{
		{
			name: "whole tree",
			root: ".",
			want: Summary{
				Files:   7,
				Dirs:    4, // docs, empty, internal, internal/a
				Bytes:   272,
				ByExt:   map[string]int{"": 1, ".md": 2, ".mod": 1, ".go": 3},
				Largest: "docs/guide.md",
			},
			hint: "Skip names that start with \".\" (return fs.SkipDir for a directory, nil for a file), " +
				"but not root: \".\" starts with a dot too.",
		},
		{
			name: "a subdirectory",
			root: "internal",
			want: Summary{
				Files:   2,
				Dirs:    1, // internal/a
				Bytes:   140,
				ByExt:   map[string]int{".go": 2},
				Largest: "internal/a/a.go",
			},
			hint: "Do not count root itself as a directory.",
		},
		{
			name: "root is a hidden directory",
			root: ".git",
			want: Summary{
				Files:   2,
				Dirs:    1, // .git/objects
				Bytes:   1200,
				ByExt:   map[string]int{"": 2},
				Largest: ".git/objects/ab",
			},
			hint: "Never skip root, even when its name starts with \".\".",
		},
		{
			name: "an empty directory",
			root: "empty",
			want: Summary{},
			hint: "An empty directory has no files and no directories below it.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Summarize(project, tt.root)
			if err != nil {
				t.Fatalf("Summarize(project, %q) returned error %v; want nil", tt.root, err)
			}

			if got.Files != tt.want.Files || got.Dirs != tt.want.Dirs || got.Bytes != tt.want.Bytes ||
				got.Largest != tt.want.Largest || !maps.Equal(got.ByExt, tt.want.ByExt) {
				t.Errorf("Summarize(project, %q) =\n  %+v\nwant\n  %+v\n%s", tt.root, got, tt.want, tt.hint)
			}
		})
	}
}

func TestSummarizeEmptyFiles(t *testing.T) {
	fsys := fstest.MapFS{"a/one.txt": {}, "a/two.txt": {}, "b.txt": {}}

	got, err := Summarize(fsys, ".")
	if err != nil {
		t.Fatalf("Summarize returned error %v for a tree of empty files; want nil", err)
	}

	if got.Files != 3 || got.Bytes != 0 || got.Largest != "a/one.txt" {
		t.Errorf("Summarize of the empty files a/one.txt, a/two.txt and b.txt: Files %d, Bytes %d, Largest %q; want 3, 0 and %q. "+
			"All sizes are equal, so Largest is the first file walked, even though its size is 0.",
			got.Files, got.Bytes, got.Largest, "a/one.txt")
	}
}

func TestSummarizeMissingRoot(t *testing.T) {
	_, err := Summarize(project, "no/such/dir")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Summarize(project, \"no/such/dir\") returned error %v; want an error that wraps fs.ErrNotExist. "+
			"WalkDir passes the error for a missing root to your function; return it.", err)
	}
}

// TestProjectIsValid checks the test's own file system with fstest.TestFS,
// which exercises an fs.FS implementation and the files it should contain.
func TestProjectIsValid(t *testing.T) {
	if err := fstest.TestFS(project, "docs/guide.md", "internal/a/a.go"); err != nil {
		t.Fatal(err)
	}
}
