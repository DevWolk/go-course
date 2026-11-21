// Package runner builds and runs lesson code with the local Go toolchain:
// go build and the program for Run, go test for Test.
package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Defaults for Runner fields left zero.
const (
	DefaultTimeout   = 30 * time.Second
	DefaultMaxOutput = 1 << 20
)

// Runner runs the go command.
type Runner struct {
	Go        string        // go binary; "go" when empty
	Timeout   time.Duration // per run, including the build
	MaxOutput int           // bytes of output kept
}

// Result is the outcome of one run or test.
type Result struct {
	Output   string `json:"output"`
	ExitCode int    `json:"exitCode"`
	// BuildFailed is set when Run could not build the program; Output then
	// holds the compiler's messages and ExitCode is the go command's.
	BuildFailed bool         `json:"buildFailed"`
	TimedOut    bool         `json:"timedOut"`
	Truncated   bool         `json:"truncated"`
	Passed      bool         `json:"passed"`
	Tests       []TestResult `json:"tests,omitempty"`
	Millis      int64        `json:"millis"`
}

// TestResult is one top-level test or subtest.
type TestResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Skipped bool   `json:"skipped"`
	Output  string `json:"output"`
}

// Run builds the program in dir and runs it there. Building first tells a
// build failure from the program's own exit status, which go run reports as
// 1 either way. The timeout covers both steps.
func (r Runner) Run(ctx context.Context, dir string) (Result, error) {
	tmp, err := os.MkdirTemp("", "gocourse-run")
	if err != nil {
		return Result{}, err
	}

	defer func() { _ = os.RemoveAll(tmp) }()

	exe := filepath.Join(tmp, "lesson")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()

	start := time.Now()

	res, _, err := r.exec(ctx, run{dir: dir, combined: true, gotmp: tmp, name: r.goBin(), args: []string{"build", "-o", exe, "."}})
	if err != nil {
		return res, err
	}

	if res.ExitCode != 0 || res.TimedOut {
		res.BuildFailed = !res.TimedOut
		res.Millis = time.Since(start).Milliseconds()

		return res, nil
	}

	built := res.Output

	res, _, err = r.exec(ctx, run{dir: dir, combined: true, name: exe})
	if err != nil {
		return res, err
	}

	res.Output = built + res.Output
	res.Millis = time.Since(start).Milliseconds()
	res.Passed = res.ExitCode == 0 && !res.TimedOut

	return res, nil
}

// Test executes go test in dir and reports each test. The test binary gets
// the same time limit, so it stops itself even where killing the go command
// does not reach it.
func (r Runner) Test(ctx context.Context, dir string) (Result, error) {
	tmp, err := os.MkdirTemp("", "gocourse-test")
	if err != nil {
		return Result{}, err
	}

	defer func() { _ = os.RemoveAll(tmp) }()

	ctx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()

	args := []string{"test", "-json", "-count=1", "-timeout=" + r.timeout().String(), "."}

	res, stdout, err := r.exec(ctx, run{dir: dir, testJSON: true, gotmp: tmp, name: r.goBin(), args: args})
	if err != nil {
		return res, err
	}

	general, tests := parseTestJSON(stdout)
	res.Output = general + res.Output
	res.Tests = tests
	res.Passed = res.ExitCode == 0 && !res.TimedOut && len(tests) > 0

	for _, t := range tests {
		if !t.Passed && !t.Skipped {
			res.Passed = false
		}
	}

	return res, nil
}

func (r Runner) timeout() time.Duration {
	if r.Timeout <= 0 {
		return DefaultTimeout
	}

	return r.Timeout
}

func (r Runner) goBin() string {
	if r.Go == "" {
		return "go"
	}

	return r.Go
}

// run describes one command: the go command or the program it built.
type run struct {
	dir      string
	combined bool   // both streams in write order in Result.Output
	testJSON bool   // stdout is go test -json; keep every result event
	gotmp    string // GOTMPDIR for the go command, removed by the caller
	name     string
	args     []string
}

// exec runs c in c.dir until ctx is done. Result.Output holds stderr, or both
// streams in write order when combined; otherwise stdout is returned
// separately. A non-zero exit is a result, not an error.
func (r Runner) exec(ctx context.Context, c run) (Result, string, error) {
	limit := r.MaxOutput
	if limit <= 0 {
		limit = DefaultMaxOutput
	}

	cmd := exec.CommandContext(ctx, c.name, c.args...) //nolint:gosec // G204: runs the go command or the program it built from the learner's lesson, which is the point
	cmd.Dir = c.dir

	cmd.Env = append(os.Environ(),
		"GOTOOLCHAIN=local", // never download a toolchain for a lesson
		"GOPROXY=off",       // lessons use the standard library only
		"GOWORK=off",
		"GOENV=off", // GOFLAGS and the like from go env -w stay out
		"GOFLAGS=",
		"CGO_ENABLED=0",
	)
	if c.gotmp != "" {
		// A killed go command leaves its work directory behind; here it
		// goes with the caller's temporary directory.
		cmd.Env = append(cmd.Env, "GOTMPDIR="+c.gotmp)
	}

	stop := configure(cmd)

	var stdout capture = &capped{limit: limit}
	if c.testJSON {
		stdout = &testCapped{limit: limit}
	}

	stderr := &capped{limit: limit}
	cmd.Stdout, cmd.Stderr = stdout, stderr

	if c.combined {
		cmd.Stdout = stderr
	}

	start := time.Now()
	err := cmd.Run()

	stop()

	res := Result{
		Millis:    time.Since(start).Milliseconds(),
		TimedOut:  errors.Is(ctx.Err(), context.DeadlineExceeded),
		Truncated: stdout.Truncated() || stderr.Truncated(),
	}

	var exit *exec.ExitError

	switch {
	case err == nil:
	case errors.As(err, &exit):
		res.ExitCode = exit.ExitCode()
	case errors.Is(err, exec.ErrWaitDelay):
		// The command ended, but a process it started kept its output
		// open; stop has ended that process.
		res.ExitCode = cmd.ProcessState.ExitCode()

		stderr.note("\nThe program ended, but a process it started kept running with its output open; it was stopped.\n")
	case res.TimedOut:
		res.ExitCode = -1
	default:
		return res, "", err
	}

	if res.TimedOut {
		stderr.note("\nStopped after " + r.timeout().String() + ".\n")
	}

	res.Output = stderr.String()

	return res, stdout.String(), nil
}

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
