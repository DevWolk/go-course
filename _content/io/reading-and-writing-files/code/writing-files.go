// Writing files in Go follows similar patterns to the
// ones we saw earlier for reading.

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

// check is declared in an earlier example's file.

func exampleWritingFiles() {

	// To start, here's how to dump a string (or just
	// bytes) into a file.
	d1 := []byte("hello\ngo\n")
	path1 := filepath.Join(os.TempDir(), "dat1")
	err := os.WriteFile(path1, d1, 0644)
	check(err)

	// For more granular writes, open a file for writing.
	path2 := filepath.Join(os.TempDir(), "dat2")
	f, err := os.Create(path2)
	check(err)

	// You can `Write` byte slices as you'd expect.
	d2 := []byte{115, 111, 109, 101, 10}
	n2, err := f.Write(d2)
	check(err)
	fmt.Printf("wrote %d bytes\n", n2)

	// A `WriteString` is also available.
	n3, err := f.WriteString("writes\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n3)

	// Issue a `Sync` to flush writes to stable storage.
	check(f.Sync())

	// `bufio` provides buffered writers in addition
	// to the buffered readers we saw earlier.
	w := bufio.NewWriter(f)
	n4, err := w.WriteString("buffered\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n4)

	// Use `Flush` to ensure all buffered operations have
	// been applied to the underlying writer.
	check(w.Flush())

	// `Close` can report that data did not reach the
	// file, so check its error after writing.
	check(f.Close())

	// `os.Create` empties a file that exists. To add to
	// the end instead, open the file with `os.O_APPEND`.
	// `os.O_CREATE` creates the file if it is missing.
	f, err = os.OpenFile(path2, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	check(err)
	n5, err := f.WriteString("appended\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n5)
	check(f.Close())
}
