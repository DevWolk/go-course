package main

import (
	"flag"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write the golden files instead of comparing with them")

// TestMain runs once for the package, in place of the tests, and m.Run runs
// them. Report shows local times, so the tests need a fixed time zone.
func TestMain(m *testing.M) {
	time.Local = time.UTC

	m.Run()
}

func TestReport(t *testing.T) {
	golden(t, "report", Report(runs), *update)
}

func TestReportWithoutRuns(t *testing.T) {
	golden(t, "empty", Report(nil), *update)
}

// TestReportManyRuns stands for a slow test: go test -short skips it.
func TestReportManyRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: formats 100,000 runs")
	}

	const n = 100_000

	many := make([]Run, n)
	for i := range many {
		many[i] = runs[i%len(runs)]
	}

	if got, want := strings.Count(Report(many), "\n"), n+2; got != want {
		t.Errorf("Report with %d runs has %d lines, want %d", n, got, want)
	}
}
