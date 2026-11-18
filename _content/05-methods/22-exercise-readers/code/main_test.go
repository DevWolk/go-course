package main

import (
	"bytes"
	"io"
	"testing"
)

func TestMyReaderFillsWithA(t *testing.T) {
	var r io.Reader = MyReader{}

	for _, size := range []int{1, 7, 1024, 4096} {
		b := make([]byte, size)

		n, err := r.Read(b)
		if err != nil {
			t.Errorf("Read into a %d-byte slice returned error %v, want nil: the stream never ends", size, err)
			continue
		}

		if n < 1 || n > size {
			t.Errorf("Read into a %d-byte slice returned n = %d, want 1 to %d", size, n, size)
			continue
		}

		if i := firstNotA(b[:n]); i >= 0 {
			t.Errorf("Read into a %d-byte slice put %q at index %d, want 'A'", size, b[i], i)
		}
	}
}

func TestMyReaderNeverEnds(t *testing.T) {
	const total = 1 << 20 // 1 MiB, as reader.Validate reads

	var r io.Reader = MyReader{}

	b := make([]byte, 1000)
	for read := 0; read < total; {
		n, err := r.Read(b)
		if err != nil {
			t.Fatalf("Read returned error %v after %d bytes, want an endless stream of 'A'", err, read)
		}

		if n < 1 || n > len(b) {
			t.Fatalf("Read into a %d-byte slice returned n = %d after %d bytes, want 1 to %d", len(b), n, read, len(b))
		}

		if i := firstNotA(b[:n]); i >= 0 {
			t.Fatalf("Read put %q at offset %d of the stream, want 'A'", b[i], read+i)
		}

		read += n
	}
}

// firstNotA returns the index of the first byte in b that is not 'A', or -1.
func firstNotA(b []byte) int {
	return bytes.IndexFunc(b, func(r rune) bool { return r != 'A' })
}
