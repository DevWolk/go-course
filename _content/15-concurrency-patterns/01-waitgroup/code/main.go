package main

import (
	"fmt"
	"sync"
	"time"
)

// fetch stands in for a slow network call.
func fetch(url string) int {
	time.Sleep(100 * time.Millisecond)

	return len(url) * 1000
}

func main() {
	urls := []string{"https://go.dev", "https://pkg.go.dev", "https://go.dev/blog"}

	// Go 1.25 and later: wg.Go starts f in a new goroutine and counts it.
	start := time.Now()
	sizes := make([]int, len(urls))

	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Go(func() {
			sizes[i] = fetch(url) // each goroutine writes only its own element
		})
	}

	wg.Wait() // after Wait, every write above is visible here

	fmt.Println("wg.Go:     ", sizes, "in", time.Since(start).Round(100*time.Millisecond))

	// The same with Add and Done, as code written before Go 1.25 does it.
	start = time.Now()
	sizes = make([]int, len(urls))

	var old sync.WaitGroup

	for i, url := range urls {
		old.Add(1) // before the go statement, never inside the goroutine
		go func() {
			defer old.Done()
			sizes[i] = fetch(url)
		}()
	}

	old.Wait()

	fmt.Println("Add/Done:  ", sizes, "in", time.Since(start).Round(100*time.Millisecond))

	// One after another, for comparison.
	start = time.Now()
	for i, url := range urls {
		sizes[i] = fetch(url)
	}

	fmt.Println("sequential:", sizes, "in", time.Since(start).Round(100*time.Millisecond))
}
