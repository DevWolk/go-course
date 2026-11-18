package main

import (
	"fmt"
	"strings"
	"testing"
)

// Entry is one line of a log.
type Entry struct {
	Level string // DEBUG, INFO, WARN or ERROR
	Msg   string
}

// ParseEntry parses a line such as "WARN disk almost full".
func ParseEntry(line string) (Entry, error) {
	level, msg, ok := strings.Cut(strings.TrimSpace(line), " ")
	if !ok || msg == "" {
		return Entry{}, fmt.Errorf("parse entry %q: want a level and a message", line)
	}

	switch level {
	case "DEBUG", "INFO", "WARN", "ERROR":
	default:
		return Entry{}, fmt.Errorf("parse entry %q: unknown level %q", line, level)
	}

	return Entry{Level: level, Msg: msg}, nil
}

// readTestdata is a test helper. It returns the contents of the file
// testdata/name and stops the test when the file cannot be read.
func readTestdata(t testing.TB, name string) string {
	// TODO: mark this function as a helper, read the file with os.ReadFile
	// and stop the test with t.Fatal or t.Fatalf when that fails.
	return ""
}

// testParseEntry is the body of a test for parse, a function that should
// behave like ParseEntry. It parses the line in testdata/warn.log, which
// should give Entry{Level: "WARN", Msg: "disk almost full"}.
func testParseEntry(t testing.TB, parse func(string) (Entry, error)) {
	// TODO: read the line with readTestdata, parse it, and report a wrong
	// level, a wrong message or an error.
}

func main() {
	for _, line := range []string{"WARN disk almost full", "NOTICE low battery", "INFO"} {
		e, err := ParseEntry(line)
		fmt.Printf("%+v %v\n", e, err)
	}
}
