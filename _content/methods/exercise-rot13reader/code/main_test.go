package main

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

var rot13Tests = []struct{ in, want string }{
	{"Lbh penpxrq gur pbqr!", "You cracked the code!"},
	{"abcdefghijklmnopqrstuvwxyz", "nopqrstuvwxyzabcdefghijklm"},
	{"ABCDEFGHIJKLMNOPQRSTUVWXYZ", "NOPQRSTUVWXYZABCDEFGHIJKLM"},
	{"Hello, Gopher 2026!", "Uryyb, Tbcure 2026!"},
	{"@[`{ 0123456789", "@[`{ 0123456789"}, // the characters next to the letters stay
	{"héllo wörld", "uéyyb jöeyq"},         // only ASCII letters change
	{"", ""},
}

func TestRot13Reader(t *testing.T) {
	sources := []struct {
		name string
		wrap func(io.Reader) io.Reader
		hint string
	}{
		{"a strings.Reader", func(r io.Reader) io.Reader { return r }, ""},
		{
			"a reader that returns one byte per Read", iotest.OneByteReader,
			"change only the n bytes that Read returned",
		},
		{
			"a reader that returns its last bytes together with io.EOF", iotest.DataErrReader,
			"change the n bytes that Read returned even when it also returns an error",
		},
	}

	for _, src := range sources {
		failed := false

		for _, tt := range rot13Tests {
			got, err := readAll(&rot13Reader{src.wrap(strings.NewReader(tt.in))})
			if err != nil {
				t.Errorf("reading %q through rot13Reader over %s: %v", tt.in, src.name, err)
				break
			}

			if got != tt.want {
				t.Errorf("reading %q through rot13Reader over %s gave %q, want %q", tt.in, src.name, got, tt.want)
				failed = true
			}
		}

		if failed && src.hint != "" {
			t.Log("Hint:", src.hint)
		}
	}
}

func TestRot13ReaderPassesErrorsOn(t *testing.T) {
	errBroken := errors.New("broken stream")
	r := &rot13Reader{iotest.ErrReader(errBroken)}

	n, err := r.Read(make([]byte, 8))
	if n != 0 || !errors.Is(err, errBroken) {
		t.Errorf("Read from rot13Reader over a reader that fails with %q = %d, %v; want 0, %v", errBroken, n, err, errBroken)
	}
}

// maxReads is how many times readAll calls Read before it gives up.
const maxReads = 1000

// readAll reads r to io.EOF in small pieces. Unlike io.ReadAll it gives up
// after maxReads calls, so a Read that never returns io.EOF fails the test
// instead of hanging it.
func readAll(r io.Reader) (string, error) {
	var out []byte

	buf := make([]byte, 8)

	for range maxReads {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)

		if errors.Is(err, io.EOF) {
			return string(out), nil
		}

		if err != nil {
			return string(out), err
		}
	}

	return string(out), errors.New("the Read method never returned io.EOF; return the error the wrapped reader returns")
}
