package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestGrep(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		substr string
		want   string
	}{
		{name: "some lines match", input: "apple\nbanana\npineapple\n", substr: "apple", want: "apple\npineapple\n"},
		{name: "no line matches", input: "apple\nbanana\n", substr: "kiwi", want: ""},
		{name: "empty input", input: "", substr: "a", want: ""},
		{name: "last line without a newline", input: "red\ngreen", substr: "green", want: "green\n"},
		{name: "Windows line endings", input: "one\r\ntwo\r\n", substr: "o", want: "one\ntwo\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			n, err := Grep(&out, strings.NewReader(tt.input), tt.substr, 1024)
			if err != nil {
				t.Fatalf("Grep(%q, %q) returned error %v; want nil", tt.input, tt.substr, err)
			}

			if out.String() != tt.want {
				t.Errorf("Grep(%q, %q) wrote %q; want %q", tt.input, tt.substr, out.String(), tt.want)
			}

			if want := strings.Count(tt.want, "\n"); n != want {
				t.Errorf("Grep(%q, %q) returned %d; want %d, the number of lines written", tt.input, tt.substr, n, want)
			}
		})
	}
}

func TestGrepLongLines(t *testing.T) {
	tests := []struct {
		name    string
		lineLen int // bytes in the long line, without "\n"
		maxLine int
		tooLong bool
	}{
		{name: "200 KB line, 1 MB limit", lineLen: 200_000, maxLine: 1 << 20},
		{name: "line of exactly maxLine bytes", lineLen: 100, maxLine: 100},
		{name: "line one byte over maxLine", lineLen: 101, maxLine: 100, tooLong: true},
		{name: "5000-byte line, 1000-byte limit", lineLen: 5000, maxLine: 1000, tooLong: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			long := strings.Repeat("x", tt.lineLen-1) + "!"
			input := "first!\n" + long + "\nlast!\n"

			var out bytes.Buffer

			n, err := Grep(&out, strings.NewReader(input), "!", tt.maxLine)

			if tt.tooLong {
				if !errors.Is(err, bufio.ErrTooLong) {
					t.Errorf("a %d-byte line with maxLine %d: Grep returned error %v; want an error that wraps "+
						"bufio.ErrTooLong. Return sc.Err() after the loop, and make sure the buffer you pass to "+
						"sc.Buffer has no capacity larger than the limit.", tt.lineLen, tt.maxLine, err)
				}

				if out.String() != "first!\n" {
					t.Errorf("Grep wrote %s; want only %q, the line before the long one. Stop at the long line, "+
						"and flush the bufio.Writer even when reading fails.", short(out.String()), "first!\n")
				}

				return
			}

			if err != nil {
				t.Fatalf("a %d-byte line with maxLine %d: Grep returned error %v; want nil. "+
					"Use sc.Buffer to allow lines of maxLine bytes; the buffer also has to hold the \"\\n\".",
					tt.lineLen, tt.maxLine, err)
			}

			if n != 3 || out.String() != input {
				t.Errorf("a %d-byte line with maxLine %d: Grep returned %d and wrote %d bytes; want 3 lines, %d bytes",
					tt.lineLen, tt.maxLine, n, out.Len(), len(input))
			}
		})
	}
}

// short quotes s, or its start if s is long.
func short(s string) string {
	if len(s) <= 40 {
		return fmt.Sprintf("%q", s)
	}

	return fmt.Sprintf("%q... (%d bytes)", s[:40], len(s))
}

func TestGrepReadError(t *testing.T) {
	errDisk := errors.New("disk on fire")
	r := io.MultiReader(strings.NewReader("hit 1\nmiss\nhit 2\n"), iotest.ErrReader(errDisk))

	var out bytes.Buffer

	n, err := Grep(&out, r, "hit", 1024)
	if !errors.Is(err, errDisk) {
		t.Errorf("reading failed with %q after three lines; Grep returned error %v. "+
			"The loop over sc.Scan() also ends on a read error; check sc.Err() after it.", errDisk, err)
	}

	if n != 2 || out.String() != "hit 1\nhit 2\n" {
		t.Errorf("Grep returned %d and wrote %q; want 2 and %q, the lines matched before the error",
			n, out.String(), "hit 1\nhit 2\n")
	}
}

var errFull = errors.New("disk full")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errFull }

func TestGrepWriteError(t *testing.T) {
	_, err := Grep(failingWriter{}, strings.NewReader("a\nb\nc\n"), "", 1024)
	if !errors.Is(err, errFull) {
		t.Errorf("every write to w fails with %q; Grep returned error %v. Return write errors, "+
			"including the one from Flush.", errFull, err)
	}
}

// countingWriter counts the Write calls it gets.
type countingWriter struct {
	bytes.Buffer
	calls int
}

func (c *countingWriter) Write(p []byte) (int, error) {
	c.calls++

	return c.Buffer.Write(p)
}

func TestGrepBuffersOutput(t *testing.T) {
	var input strings.Builder
	for range 1000 {
		input.WriteString("match line\n")
	}

	var out countingWriter

	n, err := Grep(&out, strings.NewReader(input.String()), "match", 1024)
	if err != nil {
		t.Fatalf("Grep returned error %v; want nil", err)
	}

	if n != 1000 || out.String() != input.String() {
		t.Fatalf("Grep returned %d and wrote %d bytes; want 1000 lines, %d bytes. "+
			"If the end is missing, call Flush on the bufio.Writer before returning.", n, out.Len(), input.Len())
	}

	if out.calls > 10 {
		t.Errorf("w got %d Write calls for 1000 lines; want 10 or fewer. "+
			"Wrap w in bufio.NewWriter and write the lines to that.", out.calls)
	}
}
