package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Lap is one lap of a run.
type Lap struct {
	Name    string
	Meters  int
	Seconds int
}

// Paces returns the pace of each lap in seconds per kilometre.
func Paces(laps []Lap) []int {
	paces := make([]int, 0, len(laps))
	for _, l := range laps {
		paces = append(paces, l.Seconds*1000/l.Meters)
	}

	return paces
}

// Names returns the names of all laps, separated by ", ".
func Names(laps []Lap) string {
	size := 0
	for _, l := range laps {
		size += len(", ") + len(l.Name)
	}

	var b strings.Builder
	b.Grow(size)

	for i, l := range laps {
		if i > 0 {
			b.WriteString(", ")
		}

		b.WriteString(l.Name)
	}

	return b.String()
}

// AppendLap appends a line such as "warm-up: 1000 m in 330 s\n" to dst and
// returns the longer slice, like append does.
func AppendLap(dst []byte, l Lap) []byte {
	dst = append(dst, l.Name...)
	dst = append(dst, ": "...)
	dst = strconv.AppendInt(dst, int64(l.Meters), 10)
	dst = append(dst, " m in "...)
	dst = strconv.AppendInt(dst, int64(l.Seconds), 10)

	return append(dst, " s\n"...)
}

// WriteLaps writes the line of each lap to w.
func WriteLaps(w io.Writer, laps []Lap) error {
	var buf []byte
	for _, l := range laps {
		buf = AppendLap(buf[:0], l)

		if _, err := w.Write(buf); err != nil {
			return err
		}
	}

	return nil
}

func main() {
	laps := []Lap{{"warm-up", 1000, 330}, {"fast", 400, 80}, {"cool-down", 1200, 420}}

	fmt.Println(Paces(laps))
	fmt.Println(Names(laps))

	if err := WriteLaps(os.Stdout, laps); err != nil {
		log.Fatal(err)
	}

	many := make([]Lap, 1000)
	for i := range many {
		many[i] = Lap{Name: "lap", Meters: 400 + i, Seconds: 1000 + i}
	}

	buf := make([]byte, 0, 100)

	fmt.Println("allocations for 1000 laps:")
	fmt.Println("  Paces    ", testing.AllocsPerRun(10, func() { Paces(many) }))
	fmt.Println("  Names    ", testing.AllocsPerRun(10, func() { Names(many) }))
	fmt.Println("  WriteLaps", testing.AllocsPerRun(10, func() { _ = WriteLaps(io.Discard, many) }))
	fmt.Println("allocations for one line:")
	fmt.Println("  AppendLap", testing.AllocsPerRun(10, func() { buf = AppendLap(buf[:0], many[0]) }))
}
