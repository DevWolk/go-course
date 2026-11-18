package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Grep writes to w every line of r that contains substr, each followed by
// "\n", and returns how many lines it wrote.
//
//   - Lines may be up to maxLine bytes long, not counting the "\n". A longer
//     line stops Grep with an error that wraps bufio.ErrTooLong.
//   - Grep returns the first error from reading r or writing w. The lines it
//     matched before a read error are still written to w.
//   - Output goes through a bufio.Writer, so w gets a few large writes, not
//     one per line.
func Grep(w io.Writer, r io.Reader, substr string, maxLine int) (int, error) {
	sc := bufio.NewScanner(r)
	// The buffer has to hold the line and its "\n". With a nil buffer the
	// limit is maxLine+1 and nothing larger.
	sc.Buffer(nil, maxLine+1)

	bw := bufio.NewWriter(w)
	want := []byte(substr)
	count := 0

	for sc.Scan() {
		line := sc.Bytes() // valid until the next Scan; no copy needed here
		if !bytes.Contains(line, want) {
			continue
		}

		if _, err := bw.Write(line); err != nil {
			return count, err
		}

		if err := bw.WriteByte('\n'); err != nil {
			return count, err
		}

		count++
	}

	// Flush in any case, so the lines matched before a read error reach w.
	// errors.Join keeps both errors if both steps fail.
	return count, errors.Join(sc.Err(), bw.Flush())
}

const logText = `12:00:01 sync started
12:00:02 upload Morning_Run.fit
12:00:05 error: upload Morning_Run.fit: HTTP 503
12:00:06 upload Evening_Walk.fit
12:00:09 sync finished with 1 error
`

func main() {
	n, err := Grep(os.Stdout, strings.NewReader(logText), "upload", 1024)
	fmt.Println(n, "lines, err:", err)

	long := strings.Repeat("x", 100_000) + " upload\n"
	n, err = Grep(io.Discard, strings.NewReader(long), "upload", 1<<20)
	fmt.Println(n, "lines, err:", err)
}
