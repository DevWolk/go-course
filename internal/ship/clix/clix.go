// Package clix is what the command-line adapters share.
package clix

import (
	"errors"
	"fmt"
	"io"
	"sync"
)

// Errors that say how a command ends when there is nothing more to print.
var (
	// ErrUsage asks for the usage text and exit status 2.
	ErrUsage = errors.New("wrong arguments")
	// ErrFailed ends with exit status 1: the output already says why.
	ErrFailed = errors.New("failed")
)

// Printer writes to a terminal and keeps the first write error. The server
// logs through it while the command prints, so it is safe for concurrent use.
type Printer struct {
	mu  sync.Mutex
	w   io.Writer
	err error
}

// NewPrinter returns a printer that writes to w.
func NewPrinter(w io.Writer) *Printer { return &Printer{w: w} }

// Printf formats like fmt.Printf. It does nothing after a write error.
func (p *Printer) Printf(format string, a ...any) { _, _ = fmt.Fprintf(p, format, a...) }

func (p *Printer) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.err != nil {
		return 0, p.err
	}

	n, err := p.w.Write(b)
	p.err = err

	return n, err
}

// Err returns the first write error.
func (p *Printer) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.err
}
