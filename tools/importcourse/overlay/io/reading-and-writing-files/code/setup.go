package main

import (
	"os"
	"path/filepath"
)

// On the Go by Example site, the shell creates /tmp/dat before the program
// reads it:
//
//	$ echo "hello" > /tmp/dat
//	$ echo "go" >> /tmp/dat
//
// This init writes the same file to the directory the program reads from,
// so that Run works.
func init() {
	path := filepath.Join(os.TempDir(), "dat")
	if err := os.WriteFile(path, []byte("hello\ngo\n"), 0o644); err != nil {
		panic(err)
	}
}
