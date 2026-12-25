package runner

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

type event struct {
	Action string
	Test   string
	Output string
}

// parseTestJSON splits go test -json output into package-level output and
// per-test results in the order the tests started.
func parseTestJSON(stream string) (string, []TestResult) {
	var general strings.Builder

	var tests []TestResult

	index := map[string]int{}
	sc := bufio.NewScanner(strings.NewReader(stream))
	sc.Buffer(make([]byte, 0, 64<<10), 4<<20)

	for sc.Scan() {
		line := sc.Bytes()

		var e event
		if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &e) != nil {
			general.Write(line)
			general.WriteByte('\n')

			continue
		}

		if e.Test == "" {
			if e.Action == "output" || e.Action == "build-output" {
				general.WriteString(e.Output)
			}

			continue
		}

		i, ok := index[e.Test]
		if !ok {
			i = len(tests)
			index[e.Test] = i
			tests = append(tests, TestResult{Name: e.Test})
		}

		switch e.Action {
		case "output":
			if !framing(e.Output) {
				tests[i].Output += e.Output
			}
		case "pass":
			tests[i].Passed = true
		case "skip":
			tests[i].Skipped = true
		}
	}

	return general.String(), tests
}

// framing reports go test's own progress lines, which the per-test result
// already shows: "=== RUN", "--- FAIL:" and the like.
func framing(line string) bool {
	line = strings.TrimLeft(line, " ")
	for _, prefix := range []string{"=== RUN", "=== PAUSE", "=== CONT", "=== NAME", "--- PASS:", "--- FAIL:", "--- SKIP:"} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}

	return false
}

// testCapped keeps go test -json output: every event that is not output, so
// that each test keeps its result, and output events up to limit bytes.
type testCapped struct {
	buf       bytes.Buffer
	line      []byte // the line being written
	skipping  bool   // dropping the rest of an over-long line
	output    int    // bytes of output events kept
	limit     int
	truncated bool
}

func (c *testCapped) Write(p []byte) (int, error) {
	n := len(p)

	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			c.add(p)
			break
		}

		c.add(p[:i+1])
		c.end()

		p = p[i+1:]
	}

	return n, nil
}

func (c *testCapped) add(p []byte) {
	if c.skipping {
		return
	}

	if len(c.line)+len(p) > c.limit {
		c.truncated, c.skipping, c.line = true, true, c.line[:0]
		return
	}

	c.line = append(c.line, p...)
}

// end decides about the line just completed.
func (c *testCapped) end() {
	line := c.line
	c.line, c.skipping = c.line[:0], false

	var e struct{ Action string }
	if json.Unmarshal(line, &e) == nil && e.Action != "" && e.Action != "output" && e.Action != "build-output" {
		c.buf.Write(line)
		return
	}

	if c.output+len(line) > c.limit {
		c.truncated = true
		return
	}

	c.output += len(line)
	c.buf.Write(line)
}

func (c *testCapped) String() string { return c.buf.String() + string(c.line) }

func (c *testCapped) Truncated() bool { return c.truncated }
