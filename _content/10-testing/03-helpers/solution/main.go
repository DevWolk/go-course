package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// testParseEntry is the body of a test for parse, a function that should
// behave like ParseEntry. It parses the line in testdata/warn.log, which
// should give Entry{Level: "WARN", Msg: "disk almost full"}.
func testParseEntry(t testing.TB, parse func(string) (Entry, error)) {
	line := readTestdata(t, "warn.log")

	got, err := parse(line)
	if err != nil {
		t.Fatalf("ParseEntry(%q) returned error: %v", line, err)
	}

	if want := "WARN"; got.Level != want {
		t.Errorf("ParseEntry(%q).Level = %q, want %q", line, got.Level, want)
	}

	if want := "disk almost full"; got.Msg != want {
		t.Errorf("ParseEntry(%q).Msg = %q, want %q", line, got.Msg, want)
	}
}

func main() {
	for _, line := range []string{"WARN disk almost full", "NOTICE low battery", "INFO"} {
		e, err := ParseEntry(line)
		fmt.Printf("%+v %v\n", e, err)
	}
}
