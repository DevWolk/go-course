package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

const defaultTimeout = 10 * time.Second

// Racer returns whichever of the URLs a and b answers a GET request first. A
// failed request is not an answer. Racer gives up after 10 seconds.
func Racer(a, b string) (winner string, err error) {
	return ConfigurableRacer(a, b, defaultTimeout)
}

// ConfigurableRacer is Racer with a timeout of the caller's choice. When
// neither URL answers within timeout, it returns an error.
func ConfigurableRacer(a, b string, timeout time.Duration) (winner string, err error) {
	// TODO: request both URLs at once, take the first answer, and give up
	// after timeout. This version, from an earlier cycle, requests one URL
	// after the other and ignores timeout.
	aDuration := measureResponseTime(a)
	bDuration := measureResponseTime(b)

	if aDuration < bDuration {
		return a, nil
	}

	return b, nil
}

func measureResponseTime(url string) time.Duration {
	start := time.Now()

	resp, err := http.Get(url)
	if err == nil {
		resp.Body.Close()
	}

	return time.Since(start)
}

func main() {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer slow.Close()

	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer fast.Close()

	winner, err := Racer(slow.URL, fast.URL)
	fmt.Println("fast server wins:", winner == fast.URL, err)

	_, err = ConfigurableRacer(slow.URL, slow.URL, 50*time.Millisecond)
	fmt.Println("both too slow:", err)
}
