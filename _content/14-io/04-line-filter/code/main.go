package main

import (
	"bufio"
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
	// TODO: allow lines of maxLine bytes, buffer the output, and report
	// read and write errors.
	sc := bufio.NewScanner(r)
	count := 0

	for sc.Scan() {
		if strings.Contains(sc.Text(), substr) {
			fmt.Fprintln(w, sc.Text())
			count++
		}
	}

	return count, nil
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
