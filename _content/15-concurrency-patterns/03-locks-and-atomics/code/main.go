package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Stats counts requests. Each field says what protects it.
type Stats struct {
	total atomic.Int64 // a single number: an atomic is enough

	mu     sync.Mutex     // guards the fields below
	byPath map[string]int // requests per path
	last   string         // the most recent path
}

// Record counts one request for path.
func (s *Stats) Record(path string) {
	s.total.Add(1)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.byPath[path]++ // byPath and last change together, under one lock
	s.last = path
}

// Count returns the number of requests for path.
func (s *Stats) Count(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.byPath[path]
}

// Settings is read far more often than it is written, so readers share an
// RWMutex and only Set takes the lock exclusively.
type Settings struct {
	mu     sync.RWMutex
	values map[string]string
}

func (s *Settings) Get(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.values[key]
}

func (s *Settings) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.values[key] = value
}

const (
	idle int32 = iota
	running
)

func main() {
	stats := &Stats{byPath: map[string]int{}}
	settings := &Settings{values: map[string]string{"units": "metric"}}

	var wg sync.WaitGroup

	for i := range 100 {
		wg.Go(func() {
			if i%10 == 0 {
				stats.Record("/settings")
				settings.Set("units", "metric")
			} else {
				stats.Record("/status")
				_ = settings.Get("units")
			}
		})
	}

	wg.Wait()

	fmt.Println("total:", stats.total.Load())
	fmt.Println("/status:", stats.Count("/status"), "/settings:", stats.Count("/settings"))

	// CompareAndSwap changes the value only if it still holds the old one,
	// so exactly one goroutine moves the state from idle to running.
	var state atomic.Int32

	var winners atomic.Int32

	for range 10 {
		wg.Go(func() {
			if state.CompareAndSwap(idle, running) {
				winners.Add(1)
			}
		})
	}

	wg.Wait()

	fmt.Println("goroutines that started the job:", winners.Load())
}
