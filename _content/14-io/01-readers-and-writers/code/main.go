package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing/iotest"
)

// letters is a Reader that produces n copies of the byte b and then io.EOF.
type letters struct {
	b byte
	n int // bytes still to produce
}

func (l *letters) Read(p []byte) (int, error) {
	if l.n == 0 {
		return 0, io.EOF
	}

	k := min(len(p), l.n) // fill as much of p as there is data for
	for i := range k {
		p[i] = l.b
	}

	l.n -= k

	return k, nil
}

// readAllWrong checks err before it uses the bytes, so it loses the last
// bytes of a reader that returns data and io.EOF from the same call.
func readAllWrong(r io.Reader) string {
	var out []byte

	buf := make([]byte, 4)

	for {
		n, err := r.Read(buf)
		if err != nil {
			break
		}

		out = append(out, buf[:n]...)
	}

	return string(out)
}

// readAll uses the n bytes first and only then looks at err.
func readAll(r io.Reader) (string, error) {
	var out []byte

	buf := make([]byte, 4)

	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)

		if err == io.EOF { // Read returns io.EOF itself, never wrapped
			return string(out), nil
		}

		if err != nil {
			return string(out), err
		}
	}
}

// halfWriter breaks the Writer contract: it accepts half of p and reports
// no error.
type halfWriter struct{}

func (halfWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

func main() {
	s, _ := readAll(&letters{b: 'z', n: 10})
	fmt.Printf("letters:      %q\n", s)

	// DataErrReader returns the last bytes together with io.EOF.
	fmt.Printf("wrong loop:   %q\n", readAllWrong(iotest.DataErrReader(strings.NewReader("hello, reader"))))

	s, _ = readAll(iotest.DataErrReader(strings.NewReader("hello, reader")))
	fmt.Printf("right loop:   %q\n", s)

	// A reader that fails part-way has still delivered the bytes before the failure.
	broken := io.MultiReader(strings.NewReader("partial "), iotest.ErrReader(errors.New("disk on fire")))
	s, err := readAll(broken)
	fmt.Printf("failing:      %q, %v\n", s, err)

	// io.ReadFull wants exactly len(buf) bytes.
	buf := make([]byte, 8)
	_, err = io.ReadFull(strings.NewReader("abc"), buf)
	fmt.Println("ReadFull 3/8:", err)

	_, err = io.ReadFull(strings.NewReader(""), buf)
	fmt.Println("ReadFull 0/8:", err)

	// io.Copy notices a writer that accepts fewer bytes than it was given.
	n, err := io.Copy(halfWriter{}, strings.NewReader("twelve bytes"))
	fmt.Println("short write: ", n, err, errors.Is(err, io.ErrShortWrite))

	// bytes.Buffer and strings.Builder are Writers that keep what you write.
	var b strings.Builder
	fmt.Fprintf(&b, "%d + %d = %d", 2, 3, 5)
	fmt.Println("Builder:     ", b.String())

	var buffer bytes.Buffer
	buffer.WriteString("line one\nline two\n")
	first, _ := buffer.ReadString('\n') // a Buffer is a Reader too
	fmt.Printf("Buffer:       read %q, %d bytes left\n", first, buffer.Len())
}
