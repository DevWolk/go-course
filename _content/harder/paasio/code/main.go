package main

import (
	"bytes"
	"fmt"
	"strings"
)

// main wraps a reader, a writer and a buffer with the exercise's counters,
// uses them a few times and prints what the counters report.
func main() {
	var out strings.Builder
	wc := NewWriteCounter(&out)
	if wc == nil {
		fmt.Println("NewWriteCounter(&out) = nil")
	} else {
		for _, s := range []string{"I", " ", "never met ", "", "a gopher"} {
			n, err := wc.Write([]byte(s))
			fmt.Printf("Write(%q) = %d, %v\n", s, n, err)
		}
		n, nops := wc.WriteCount()
		fmt.Printf("out = %q, WriteCount() = %d, %d\n", out.String(), n, nops)
	}

	rc := NewReadCounter(strings.NewReader("I never met a gopher"))
	if rc == nil {
		fmt.Println("NewReadCounter(reader) = nil")
	} else {
		buf := make([]byte, 8)
		for range 4 {
			n, err := rc.Read(buf)
			fmt.Printf("Read(8-byte buf) = %d, %v\n", n, err)
		}
		n, nops := rc.ReadCount()
		fmt.Printf("ReadCount() = %d, %d\n", n, nops)
	}

	var b bytes.Buffer
	rwc := NewReadWriteCounter(&b)
	if rwc == nil {
		fmt.Println("NewReadWriteCounter(&b) = nil")
	} else {
		n, err := rwc.Write([]byte("hello"))
		fmt.Printf("Write(%q) = %d, %v\n", "hello", n, err)
		n, err = rwc.Read(make([]byte, 3))
		fmt.Printf("Read(3-byte buf) = %d, %v\n", n, err)
		written, wops := rwc.WriteCount()
		read, rops := rwc.ReadCount()
		fmt.Printf("WriteCount() = %d, %d; ReadCount() = %d, %d\n", written, wops, read, rops)
	}
}
