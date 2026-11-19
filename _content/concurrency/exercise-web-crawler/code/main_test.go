package main

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"
)

const (
	// crawlTimeout bounds every Crawl call, so a deadlock fails the test
	// instead of hanging it.
	crawlTimeout = 10 * time.Second
	// companyWait is how long a fetch waits for a second fetch to start.
	companyWait = 3 * time.Second
)

// Every test crawls its own site, so a cache of fetched URLs that outlives
// one Crawl call does not change the result of another test.

func TestCrawlFetchesEachPageOnce(t *testing.T) {
	const site = "https://once.example/"

	web := newFakeWeb(map[string]webPage{
		site:       {"Home", []string{site + "a", site + "b"}},
		site + "a": {"A", []string{site, site + "b", site + "c"}},
		site + "b": {"B", []string{site, site + "a", site + "c"}},
		site + "c": {"C", []string{site, site + "a", site + "missing"}},
	}, 0, false)

	runCrawl(t, site, 5, web)

	fetches, _, _ := web.stats()
	for _, url := range []string{site, site + "a", site + "b", site + "c", site + "missing"} {
		switch n := fetches[url]; n {
		case 1:
		case 0:
			t.Errorf("Crawl did not fetch %s; it is within depth 5 of %s", url, site)
		default:
			t.Errorf("Crawl fetched %s %d times, want once", url, n)
		}
	}
}

func TestCrawlStopsAtDepth(t *testing.T) {
	for _, depth := range []int{0, 1, 3} {
		// A chain of pages: 0 links to 1, 1 links to 2, and so on.
		site := fmt.Sprintf("https://depth%d.example/", depth)
		pages := map[string]webPage{}

		for i := range 5 {
			pages[fmt.Sprint(site, i)] = webPage{fmt.Sprint("Page ", i), []string{fmt.Sprint(site, i+1)}}
		}

		web := newFakeWeb(pages, 0, false)
		start := site + "0"
		runCrawl(t, start, depth, web)

		fetches, _, _ := web.stats()
		for i := range 6 {
			url := fmt.Sprint(site, i)

			want := 0
			if i < depth {
				want = 1
			}

			if got := fetches[url]; got != want {
				t.Errorf("Crawl(%q, %d, fetcher) fetched %s %d times, want %d", start, depth, url, got, want)
			}
		}
	}
}

func TestCrawlFetchesInParallel(t *testing.T) {
	const site = "https://parallel.example/"

	pages := map[string]webPage{
		site: {"Home", []string{site + "1", site + "2", site + "3", site + "4"}},
	}
	for i := 1; i <= 4; i++ {
		pages[fmt.Sprint(site, i)] = webPage{fmt.Sprint("Page ", i), []string{site}}
	}

	web := newFakeWeb(pages, 20*time.Millisecond, true)
	runCrawl(t, site, 2, web)

	fetches, done, maxInFlight := web.stats()
	for _, url := range slices.Sorted(maps.Keys(pages)) {
		switch {
		case fetches[url] == 0:
			t.Errorf("Crawl returned without fetching %s: wait for the goroutines Crawl starts (sync.WaitGroup or a channel)", url)
		case done[url] < fetches[url]:
			t.Errorf("Crawl returned while %s was still being fetched: wait for the goroutines Crawl starts (sync.WaitGroup or a channel)", url)
		}
	}

	if maxInFlight < 2 {
		t.Error("Crawl fetched one page at a time: fetch the pages a page links to in parallel, each in its own goroutine")
	}
}

// runCrawl calls Crawl and stops the test if it does not return in time.
func runCrawl(t *testing.T, url string, depth int, f Fetcher) {
	t.Helper()

	done := make(chan struct{})

	go func() {
		defer close(done)
		Crawl(url, depth, f)
	}()

	select {
	case <-done:
	case <-time.After(crawlTimeout):
		t.Fatalf("Crawl(%q, %d, fetcher) did not return within %v: does it wait for something that never happens?", url, depth, crawlTimeout)
	}
}

// webPage is one page of a fake web: its body and the URLs it links to.
type webPage struct {
	body  string
	links []string
}

// fakeWeb is a Fetcher over a fixed set of pages that records every fetch.
// A URL it has no page for is an error, like a missing page.
type fakeWeb struct {
	pages   map[string]webPage
	latency time.Duration // how long each fetch takes
	// meet makes every fetch after the first wait until another fetch is in
	// progress, or until companyWait has passed.
	meet bool

	mu          sync.Mutex
	fetches     map[string]int // Fetch calls per URL
	done        map[string]int // Fetch calls that have returned, per URL
	calls       int
	inFlight    int
	maxInFlight int
	company     chan struct{} // closed once two fetches overlap, or on giving up
	companyOnce sync.Once
}

func newFakeWeb(pages map[string]webPage, latency time.Duration, meet bool) *fakeWeb {
	return &fakeWeb{
		pages:   pages,
		latency: latency,
		meet:    meet,
		fetches: map[string]int{},
		done:    map[string]int{},
		company: make(chan struct{}),
	}
}

func (w *fakeWeb) Fetch(url string) (string, []string, error) {
	w.mu.Lock()
	w.calls++
	first := w.calls == 1
	w.fetches[url]++
	w.inFlight++
	w.maxInFlight = max(w.maxInFlight, w.inFlight)

	if w.inFlight > 1 {
		w.companyOnce.Do(func() { close(w.company) })
	}
	w.mu.Unlock()

	if w.meet && !first {
		select {
		case <-w.company:
		case <-time.After(companyWait):
			// The crawler fetches one page at a time; stop waiting.
			w.companyOnce.Do(func() { close(w.company) })
		}
	}

	time.Sleep(w.latency)

	w.mu.Lock()
	w.inFlight--
	w.done[url]++
	w.mu.Unlock()

	if p, ok := w.pages[url]; ok {
		return p.body, p.links, nil
	}

	return "", nil, fmt.Errorf("not found: %s", url)
}

// stats returns copies of the fetch counts and the most fetches that were
// in progress at the same time.
func (w *fakeWeb) stats() (fetches, done map[string]int, maxInFlight int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	return maps.Clone(w.fetches), maps.Clone(w.done), w.maxInFlight
}
