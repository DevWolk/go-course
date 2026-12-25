package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"regexp"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"time"
)

// parse reads a line such as "2026-05-04 morning run 10250 m".
func parse(line string) (name string, meters int, ok bool) {
	re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} (.+) (\d+) m$`)

	m := re.FindStringSubmatch(line)
	if m == nil {
		return "", 0, false
	}

	meters, err := strconv.Atoi(m[2])

	return m[1], meters, err == nil
}

// totals adds up the meters of all lines by name.
func totals(lines []string) map[string]int {
	sum := map[string]int{}
	for _, line := range lines {
		if name, meters, ok := parse(line); ok {
			sum[name] += meters
		}
	}

	return sum
}

// report returns one line per name.
func report(sum map[string]int) string {
	var text strings.Builder
	for _, name := range slices.Sorted(maps.Keys(sum)) {
		fmt.Fprintf(&text, "%-20s %9d m\n", name, sum[name])
	}

	return text.String()
}

// makeLines returns n lines about 500 different runs.
func makeLines(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("2026-%02d-%02d run number %d %d m", 1+i%12, 1+i%28, i%500, 5000+i%7000)
	}

	return lines
}

func main() {
	cpuProfile := flag.String("cpuprofile", "", "write a CPU profile to `file`")
	memProfile := flag.String("memprofile", "", "write a memory profile to `file`")
	flag.Parse()

	if err := run(*cpuProfile, *memProfile); err != nil {
		log.Fatal(err)
	}
}

func run(cpuProfile, memProfile string) error {
	if cpuProfile != "" {
		f, err := os.Create(cpuProfile)
		if err != nil {
			return err
		}
		defer f.Close() // an error here costs only the profile

		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}

	start := time.Now()
	text := report(totals(makeLines(300_000)))

	fmt.Printf("a report of %d bytes in %v\n", len(text), time.Since(start).Round(time.Millisecond))

	if memProfile != "" {
		f, err := os.Create(memProfile)
		if err != nil {
			return err
		}
		defer f.Close() // an error here costs only the profile

		// "allocs" counts everything allocated since the start.
		return pprof.Lookup("allocs").WriteTo(f, 0)
	}

	return nil
}
