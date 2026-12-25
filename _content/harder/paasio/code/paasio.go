package main

import "io"

// Define readCounter and writeCounter types here.
type readCounter struct {
	// TODO: add the fields
}

type writeCounter struct {
	// TODO: add the fields
}

// For the return of the function NewReadWriteCounter, you must also define a type that satisfies the ReadWriteCounter interface.

func NewWriteCounter(writer io.Writer) WriteCounter {
	return nil // TODO: implement
}

func NewReadCounter(reader io.Reader) ReadCounter {
	return nil // TODO: implement
}

func NewReadWriteCounter(readwriter io.ReadWriter) ReadWriteCounter {
	return nil // TODO: implement
}

func (rc *readCounter) Read(p []byte) (int, error) {
	return 0, io.EOF // TODO: implement
}

func (rc *readCounter) ReadCount() (int64, int) {
	return 0, 0 // TODO: implement
}

func (wc *writeCounter) Write(p []byte) (int, error) {
	return 0, nil // TODO: implement
}

func (wc *writeCounter) WriteCount() (int64, int) {
	return 0, 0 // TODO: implement
}
