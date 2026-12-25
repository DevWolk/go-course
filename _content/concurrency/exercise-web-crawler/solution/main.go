package main

import (
	"fmt"
)

type Fetcher interface {
	// Fetch returns the body of URL and
	// a slice of URLs found on that page.
	Fetch(url string) (body string, urls []string, err error)
}

// Crawl uses fetcher to crawl pages starting with url, to a maximum of depth.
//
// It goes level by level: it fetches all pages of a level in parallel and waits
// for them before it starts on the pages they link to. So it reaches every page
// over the shortest path.
func Crawl(url string, depth int, fetcher Fetcher) {
	level := []string{url}
	// Only this goroutine uses seen, so the map needs no mutex.
	seen := map[string]bool{url: true}
	for ; depth > 0 && len(level) > 0; depth-- {
		// Each fetch reports the links of its page.
		links := make(chan []string)
		for _, u := range level {
			go func() { links <- fetch(u, fetcher) }()
		}
		var next []string
		for range level {
			for _, u := range <-links {
				if !seen[u] {
					seen[u] = true
					next = append(next, u)
				}
			}
		}
		level = next
	}
}

// fetch fetches one page, prints the result and returns the links on the page.
func fetch(url string, fetcher Fetcher) []string {
	body, urls, err := fetcher.Fetch(url)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	fmt.Printf("found: %s %q\n", url, body)
	return urls
}

func main() {
	Crawl("https://golang.org/", 4, fetcher)
}

// fakeFetcher is Fetcher that returns canned results.
type fakeFetcher map[string]*fakeResult

type fakeResult struct {
	body string
	urls []string
}

func (f fakeFetcher) Fetch(url string) (string, []string, error) {
	if res, ok := f[url]; ok {
		return res.body, res.urls, nil
	}
	return "", nil, fmt.Errorf("not found: %s", url)
}

// fetcher is a populated fakeFetcher.
var fetcher = fakeFetcher{
	"https://golang.org/": &fakeResult{
		"The Go Programming Language",
		[]string{
			"https://golang.org/pkg/",
			"https://golang.org/cmd/",
		},
	},
	"https://golang.org/pkg/": &fakeResult{
		"Packages",
		[]string{
			"https://golang.org/",
			"https://golang.org/cmd/",
			"https://golang.org/pkg/fmt/",
			"https://golang.org/pkg/os/",
		},
	},
	"https://golang.org/pkg/fmt/": &fakeResult{
		"Package fmt",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
	"https://golang.org/pkg/os/": &fakeResult{
		"Package os",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
}
