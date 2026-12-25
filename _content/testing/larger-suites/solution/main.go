package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Run is one training run.
type Run struct {
	Start    time.Time
	Km       float64
	Duration time.Duration
}

// Report formats runs as a table with one line per run and a total. It shows
// the start in the local time zone.
func Report(runs []Run) string {
	var (
		b     strings.Builder
		km    float64
		total time.Duration
	)

	fmt.Fprintf(&b, "%-16s  %6s  %8s  %5s\n", "start", "km", "time", "/km")

	for _, r := range runs {
		fmt.Fprintf(&b, "%-16s  %6.2f  %8v  %5s\n", r.Start.Local().Format("2006-01-02 15:04"), r.Km, r.Duration, pace(r.Duration, r.Km))
		km += r.Km
		total += r.Duration
	}

	fmt.Fprintf(&b, "%-16s  %6.2f  %8v  %5s\n", "total", km, total, pace(total, km))

	return b.String()
}

// pace formats the time per kilometre as minutes and seconds.
func pace(d time.Duration, km float64) string {
	if km == 0 {
		return "-"
	}

	s := int(d.Seconds()/km + 0.5)

	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// golden is a test helper. It compares got with the file testdata/name.golden
// and fails the test when they differ. With update set, it writes got to that
// file instead and creates testdata if needed.
func golden(t testing.TB, name, got string, update bool) {
	t.Helper()

	path := filepath.Join("testdata", name+".golden")

	if update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}

		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v; run go test -update to create it", err)
	}

	if got != string(want) {
		t.Errorf("the output differs from %s\ngot:\n%s\nwant:\n%s\nIf the new output is right, run go test -update.", path, got, want)
	}
}

var runs = []Run{
	{Start: time.Date(2026, 7, 1, 6, 30, 0, 0, time.UTC), Km: 10, Duration: 52*time.Minute + 30*time.Second},
	{Start: time.Date(2026, 7, 4, 7, 5, 0, 0, time.UTC), Km: 21.1, Duration: 1*time.Hour + 58*time.Minute},
	{Start: time.Date(2026, 7, 6, 17, 45, 0, 0, time.UTC), Km: 5.25, Duration: 24*time.Minute + 9*time.Second},
}

func main() {
	fmt.Print(Report(runs))
}
