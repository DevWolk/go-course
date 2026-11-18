package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

var errFull = errors.New("disk full")

// fullDisk accepts room bytes in total, then fails. A Write that does not
// fit writes what still fits and returns errFull, as a real file would.
type fullDisk struct {
	room int
	got  bytes.Buffer
}

func (d *fullDisk) Write(p []byte) (int, error) {
	n := min(len(p), d.room)
	d.got.Write(p[:n])
	d.room -= n

	if n < len(p) {
		return n, errFull
	}

	return n, nil
}

func TestCountingWriter(t *testing.T) {
	var out bytes.Buffer

	cw := &CountingWriter{W: &out}

	for _, s := range []string{"one ", "two ", "three"} {
		n, err := cw.Write([]byte(s))
		if n != len(s) || err != nil {
			t.Fatalf("Write(%q) = %d, %v; want %d, nil", s, n, err, len(s))
		}
	}

	if out.String() != "one two three" {
		t.Errorf("W received %q; want %q. Pass every Write on to W.", out.String(), "one two three")
	}

	if cw.Count != 13 {
		t.Errorf("Count = %d after writing 13 bytes; want 13", cw.Count)
	}
}

func TestCountingWriterFailure(t *testing.T) {
	disk := &fullDisk{room: 3}
	cw := &CountingWriter{W: disk}

	n, err := cw.Write([]byte("hello"))
	if n != 3 || !errors.Is(err, errFull) {
		t.Errorf("Write(\"hello\") to a writer with room for 3 bytes = %d, %v; want 3, %v.\n"+
			"Return the n and err that W returned, not len(p) and nil.", n, err, errFull)
	}

	if cw.Count != 3 {
		t.Errorf("Count = %d; want 3, the bytes W accepted. Add W's n, not len(p).", cw.Count)
	}
}

func TestCountingWriterWithCopy(t *testing.T) {
	cw := &CountingWriter{W: io.Discard}

	n, err := io.Copy(cw, strings.NewReader(strings.Repeat("x", 100_000)))
	if err != nil || n != 100_000 {
		t.Fatalf("io.Copy through CountingWriter = %d, %v; want 100000, nil", n, err)
	}

	if cw.Count != 100_000 {
		t.Errorf("Count = %d after io.Copy of 100000 bytes; want 100000", cw.Count)
	}
}

type result struct {
	n   int
	err error
}

func (r result) String() string { return fmt.Sprintf("%d, %v", r.n, r.err) }

func TestLimitedWriter(t *testing.T) {
	tests := []struct {
		name   string
		max    int64
		writes []string
		want   []result // one per write
		out    string   // what W should hold at the end
	}{
		{
			name:   "under the limit",
			max:    10,
			writes: []string{"abc", "def"},
			want:   []result{{3, nil}, {3, nil}},
			out:    "abcdef",
		},
		{
			name:   "exactly the limit, then one more byte",
			max:    6,
			writes: []string{"abc", "def", "g"},
			want:   []result{{3, nil}, {3, nil}, {0, ErrLimit}},
			out:    "abcdef",
		},
		{
			name:   "a write that crosses the limit",
			max:    5,
			writes: []string{"abc", "def", "g"},
			want:   []result{{3, nil}, {2, ErrLimit}, {0, ErrLimit}},
			out:    "abcde",
		},
		{
			name:   "limit zero",
			max:    0,
			writes: []string{"a"},
			want:   []result{{0, ErrLimit}},
			out:    "",
		},
		{
			name:   "an empty write at the limit",
			max:    2,
			writes: []string{"ab", ""},
			want:   []result{{2, nil}, {0, nil}},
			out:    "ab",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			lw := &LimitedWriter{W: &out, Max: tt.max}

			for i, s := range tt.writes {
				n, err := lw.Write([]byte(s))
				got := result{n, err}

				if n < len(s) && err == nil {
					t.Errorf("write %d: Write(%q) = %d, nil. A Writer that writes fewer bytes than "+
						"len(p) must return an error; return ErrLimit here.", i+1, s, n)
				}

				if got.n != tt.want[i].n || !errors.Is(got.err, tt.want[i].err) {
					t.Errorf("write %d: Write(%q) with Max %d = %v; want %v", i+1, s, tt.max, got, tt.want[i])
				}
			}

			if out.String() != tt.out {
				t.Errorf("W received %q; want %q, at most Max bytes", out.String(), tt.out)
			}
		})
	}
}

func TestLimitedWriterPassesErrors(t *testing.T) {
	tests := []struct {
		name string
		max  int64
		room int // bytes the fake disk accepts
	}{
		{name: "the write fits under the limit", max: 10, room: 4},
		{name: "the write crosses the limit", max: 5, room: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lw := &LimitedWriter{W: &fullDisk{room: tt.room}, Max: tt.max}

			n, err := lw.Write([]byte("abcdefgh"))
			if n != tt.room || !errors.Is(err, errFull) {
				t.Errorf("Write(\"abcdefgh\") with Max %d to a writer that accepts %d bytes and then fails = %d, %v;\n"+
					"want %d, %v: W failed first, so return W's n and W's error", tt.max, tt.room, n, err, tt.room, errFull)
			}
		})
	}
}

func TestLimitedWriterWithCopy(t *testing.T) {
	var out bytes.Buffer

	lw := &LimitedWriter{W: &out, Max: 20}

	n, err := io.Copy(lw, strings.NewReader(strings.Repeat("y", 1000)))
	if n != 20 || !errors.Is(err, ErrLimit) {
		t.Errorf("io.Copy of 1000 bytes into a LimitedWriter with Max 20 = %d, %v; want 20, %v", n, err, ErrLimit)
	}

	if out.Len() != 20 {
		t.Errorf("W received %d bytes; want 20", out.Len())
	}
}
