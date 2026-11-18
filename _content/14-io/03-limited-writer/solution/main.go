package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// CountingWriter passes every Write to W and counts the bytes that W
// accepted.
type CountingWriter struct {
	W     io.Writer
	Count int64
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.Count += int64(n) // n, not len(p): W may have written less

	return n, err
}

// ErrLimit is returned by LimitedWriter once its limit is reached.
var ErrLimit = errors.New("write limit reached")

// LimitedWriter passes at most Max bytes in total to W.
//
// A Write that fits under the limit goes to W unchanged. A Write that would
// go past the limit writes only the bytes that still fit and returns their
// count and ErrLimit. Once the limit is reached, every non-empty Write
// returns 0 and ErrLimit. An empty Write returns 0 and nil.
//
// When W itself fails, Write returns W's count and W's error.
type LimitedWriter struct {
	W       io.Writer
	Max     int64
	written int64 // bytes that W accepted so far
}

func (l *LimitedWriter) Write(p []byte) (int, error) {
	remaining := l.Max - l.written
	if int64(len(p)) <= remaining {
		n, err := l.W.Write(p)
		l.written += int64(n)

		return n, err
	}

	if remaining <= 0 {
		return 0, ErrLimit
	}

	n, err := l.W.Write(p[:remaining])
	l.written += int64(n)

	if err != nil {
		return n, err
	}

	return n, ErrLimit // n < len(p), so an error is required
}

func main() {
	var out strings.Builder

	cw := &CountingWriter{W: &out}
	fmt.Fprintf(cw, "hello, %s\n", "writer")
	fmt.Fprintln(cw, "second line")
	fmt.Printf("counted %d bytes, the builder holds %d\n", cw.Count, out.Len())

	var log strings.Builder

	lw := &LimitedWriter{W: &log, Max: 20}
	n, err := io.Copy(lw, strings.NewReader("this line is longer than twenty bytes"))
	fmt.Printf("copied %d bytes, err %v, kept %q\n", n, err, log.String())
}
