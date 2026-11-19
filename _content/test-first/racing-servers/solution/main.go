package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

const defaultTimeout = 10 * time.Second

// Racer returns whichever of the URLs a and b answers a GET request first.
// It gives up after 10 seconds.
func Racer(a, b string) (winner string, err error) {
	return ConfigurableRacer(a, b, defaultTimeout)
}

// ConfigurableRacer is Racer with a timeout of the caller's choice. When
// neither URL answers within timeout, it returns an error.
func ConfigurableRacer(a, b string, timeout time.Duration) (winner string, err error) {
	select {
	case <-ping(a):
		return a, nil
	case <-ping(b):
		return b, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("timed out after %v waiting for %s and %s", timeout, a, b)
	}
}

// ping requests url in a new goroutine and returns a channel that is closed
// when the request is done.
func ping(url string) chan struct{} {
	ch := make(chan struct{})

	go func() {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
		}

		close(ch)
	}()

	return ch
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
