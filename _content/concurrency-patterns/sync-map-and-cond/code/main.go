package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// Hits counts requests per host. Every host is added once and then counted
// many times by many goroutines, which is a case sync.Map is made for.
type Hits struct {
	counters sync.Map // string to *atomic.Int64
}

// Add counts one request for host.
func (h *Hits) Add(host string) {
	c, ok := h.counters.Load(host)
	if !ok {
		// Another goroutine may have stored a counter since Load.
		// LoadOrStore returns the one that is in the map in the end.
		c, _ = h.counters.LoadOrStore(host, new(atomic.Int64))
	}

	c.(*atomic.Int64).Add(1)
}

// String lists the hosts in alphabetical order.
func (h *Hits) String() string {
	var parts []string

	h.counters.Range(func(host, c any) bool {
		parts = append(parts, fmt.Sprintf("%s=%d", host, c.(*atomic.Int64).Load()))

		return true // go on
	})

	slices.Sort(parts)

	return strings.Join(parts, " ")
}

// Log is a list of lines that grows. Any number of readers can follow it,
// each from its own position.
type Log struct {
	mu      sync.Mutex // guards lines and closed
	changed *sync.Cond // uses mu; every change of lines or closed wakes the waiters
	lines   []string
	closed  bool
}

func NewLog() *Log {
	l := &Log{}
	l.changed = sync.NewCond(&l.mu)

	return l
}

// Append adds a line and wakes every waiting reader.
func (l *Log) Append(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.lines = append(l.lines, line)
	l.changed.Broadcast()
}

// Close says that no more lines follow.
func (l *Log) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.closed = true
	l.changed.Broadcast()
}

// Line returns line i and waits for it if it is not there yet. ok is false
// when the log was closed before it got that long.
func (l *Log) Line(i int) (line string, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for i >= len(l.lines) && !l.closed { // for, not if: check again after Wait
		l.changed.Wait() // unlocks mu while it waits and locks it again
	}

	if i >= len(l.lines) {
		return "", false
	}

	return l.lines[i], true
}

func main() {
	var (
		hits Hits
		wg   sync.WaitGroup
	)

	for i := range 100 {
		wg.Go(func() {
			if i%4 == 0 {
				hits.Add("go.dev")
			} else {
				hits.Add("pkg.go.dev")
			}
		})
	}

	wg.Wait()
	fmt.Println("hits:", &hits)

	log := NewLog()
	read := make([][]string, 3) // what each reader has seen

	for r := range read {
		wg.Go(func() {
			for i := 0; ; i++ {
				line, ok := log.Line(i)
				if !ok {
					return
				}

				read[r] = append(read[r], line)
			}
		})
	}

	for _, line := range []string{"connect", "sync", "done"} {
		log.Append(line)
	}

	log.Close()
	wg.Wait()

	for r, lines := range read {
		fmt.Printf("reader %d: %q\n", r, lines)
	}
}
