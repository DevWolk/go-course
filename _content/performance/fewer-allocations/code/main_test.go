package main

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

// testing.AllocsPerRun counts the allocations of the whole program, so none
// of these tests may call t.Parallel.

var threeLaps = []Lap{{"warm-up", 1000, 330}, {"fast", 400, 80}, {"cool-down", 1200, 420}}

const threeLines = "warm-up: 1000 m in 330 s\nfast: 400 m in 80 s\ncool-down: 1200 m in 420 s\n"

// manyLaps returns n laps whose names have different lengths.
func manyLaps(n int) []Lap {
	laps := make([]Lap, n)
	for i := range laps {
		laps[i] = Lap{Name: strings.Repeat("lap", 1+i%20), Meters: 1000 + i, Seconds: 300 + i}
	}

	return laps
}

// The results go into package variables. Otherwise the compiler could put
// them on the stack, and the allocation would not count.
var (
	keptInts   []int
	keptString string
)

func TestPaces(t *testing.T) {
	if got, want := Paces(threeLaps), []int{330, 200, 350}; !slices.Equal(got, want) {
		t.Fatalf("Paces(three laps) = %v; want %v", got, want)
	}

	if got := Paces(nil); len(got) != 0 {
		t.Errorf("Paces(nil) = %v; want no paces", got)
	}

	laps := manyLaps(1000)

	if n := testing.AllocsPerRun(100, func() { keptInts = Paces(laps) }); n > 1 {
		t.Errorf("Paces(1000 laps) makes %v allocations; want 1. You know how many paces there will be: "+
			"make the slice with that capacity before the loop.", n)
	}
}

func TestNames(t *testing.T) {
	tests := []struct {
		laps []Lap
		want string
	}{
		{laps: nil, want: ""},
		{laps: threeLaps[:1], want: "warm-up"},
		{laps: threeLaps, want: "warm-up, fast, cool-down"},
	}

	for _, tt := range tests {
		if got := Names(tt.laps); got != tt.want {
			t.Fatalf("Names(%d laps) = %q; want %q", len(tt.laps), got, tt.want)
		}
	}

	laps := manyLaps(1000)

	if n := testing.AllocsPerRun(100, func() { keptString = Names(laps) }); n > 1 {
		t.Errorf("Names(1000 laps) makes %v allocations; want 1. Add up the lengths of the names and separators, "+
			"and call Grow with the sum before the first write.", n)
	}
}

func TestAppendLap(t *testing.T) {
	var got []byte
	for _, l := range threeLaps {
		got = AppendLap(got, l)
	}

	if string(got) != threeLines {
		t.Fatalf("AppendLap for three laps in turn gives %q; want %q", got, threeLines)
	}

	buf := make([]byte, 0, 100)
	lap := Lap{Name: "long run", Meters: 21097, Seconds: 6300}

	if n := testing.AllocsPerRun(100, func() { buf = AppendLap(buf[:0], lap) }); n > 0 {
		t.Errorf("AppendLap makes %v allocations although dst has room for the line; want 0. "+
			"Append the parts directly: append(dst, l.Name...) and strconv.AppendInt.", n)
	}
}

func TestWriteLaps(t *testing.T) {
	var out bytes.Buffer
	if err := WriteLaps(&out, threeLaps); err != nil || out.String() != threeLines {
		t.Fatalf("WriteLaps(three laps) wrote %q and returned the error %v; want %q and nil", out.String(), err, threeLines)
	}

	laps := manyLaps(1000)

	if n := testing.AllocsPerRun(100, func() { _ = WriteLaps(io.Discard, laps) }); n > 50 {
		t.Errorf("WriteLaps(1000 laps) makes %v allocations; want at most 50. "+
			"Keep one buffer for all laps, and start each line with buf[:0].", n)
	}
}

// fullDisk is a writer with room for a number of bytes.
type fullDisk struct {
	room int
	err  error
}

func (d *fullDisk) Write(p []byte) (int, error) {
	n := min(len(p), d.room)
	d.room -= n

	if n < len(p) {
		return n, d.err
	}

	return n, nil
}

func TestWriteLapsError(t *testing.T) {
	errFull := errors.New("disk full")

	for _, room := range []int{0, 100} {
		if err := WriteLaps(&fullDisk{room: room, err: errFull}, manyLaps(10)); !errors.Is(err, errFull) {
			t.Errorf("w failed with %q after %d bytes, but WriteLaps returned the error %v", errFull, room, err)
		}
	}
}
