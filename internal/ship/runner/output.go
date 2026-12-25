package runner

import (
	"bytes"
	"io"
)

// capture collects a command's output.
type capture interface {
	io.Writer
	String() string
	Truncated() bool
}

// capped keeps the first limit bytes written to it.
type capped struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
	notes     string
}

func (c *capped) Write(p []byte) (int, error) {
	room := c.limit - c.buf.Len()
	if room <= 0 {
		c.truncated = true
		return len(p), nil
	}

	if len(p) > room {
		c.truncated = true
		c.buf.Write(p[:room])

		return len(p), nil
	}

	return c.buf.Write(p)
}

// note adds the runner's own message after the output, beyond the limit.
func (c *capped) note(s string) { c.notes += s }

func (c *capped) String() string { return c.buf.String() + c.notes }

func (c *capped) Truncated() bool { return c.truncated }
