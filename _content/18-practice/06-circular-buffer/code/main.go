package main

// Implement a circular buffer of bytes supporting both overflow-checked writes
// and unconditional, possibly overwriting, writes.
//
// We chose the provided API so that Buffer implements io.ByteReader
// and io.ByteWriter and can be used (size permitting) as a drop in
// replacement for anything using that interface.

import "fmt"

// Buffer is a circular buffer of bytes.
// TODO: add the fields it needs.
type Buffer struct{}

// NewBuffer returns an empty buffer that holds up to size bytes.
func NewBuffer(size int) *Buffer {
	return &Buffer{} // TODO
}

// ReadByte removes the oldest byte from the buffer and returns it. It returns
// an error if the buffer is empty.
func (b *Buffer) ReadByte() (byte, error) {
	return 0, nil // TODO
}

// WriteByte adds c to the buffer. It returns an error if the buffer is full.
func (b *Buffer) WriteByte(c byte) error {
	return nil // TODO
}

// Overwrite adds c to the buffer. If the buffer is full, c replaces the
// oldest byte.
func (b *Buffer) Overwrite(c byte) {
	// TODO
}

// Reset empties the buffer.
func (b *Buffer) Reset() {
	// TODO
}

func main() {
	b := NewBuffer(3)
	for _, c := range []byte("abcd") {
		if err := b.WriteByte(c); err != nil {
			fmt.Printf("write %q: %v\n", c, err)
		}
	}
	b.Overwrite('e')
	for range 4 {
		c, err := b.ReadByte()
		if err != nil {
			fmt.Println("read:", err)
			continue
		}
		fmt.Printf("read %q\n", c)
	}
}
