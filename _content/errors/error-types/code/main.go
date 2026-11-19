package main

import (
	"errors"
	"fmt"
)

// StatusError is an HTTP response whose status is outside 200-299.
type StatusError struct {
	URL    string
	Status int
}

// TODO: use a pointer receiver.
func (e StatusError) Error() string {
	return fmt.Sprintf("%s: HTTP %d", e.URL, e.Status)
}

// errNoHost is returned for a URL that the fake network does not know.
var errNoHost = errors.New("no such host")

// server stands in for the network: the status each URL answers with.
var server = map[string]int{
	"https://example.com/":        200,
	"https://example.com/old":     404,
	"https://example.com/busy":    429,
	"https://example.com/broken":  500,
	"https://example.com/offline": 503,
}

// get pretends to send a GET request to url.
func get(url string) error {
	status, ok := server[url]
	if !ok {
		return fmt.Errorf("%s: %w", url, errNoHost)
	}

	if status < 200 || status > 299 {
		return StatusError{URL: url, Status: status} // TODO: return a pointer
	}

	return nil
}

// Retryable reports whether a request that failed with err is worth sending
// again: err's chain holds a *StatusError with status 429 (Too Many Requests)
// or 500 and above (server errors).
func Retryable(err error) bool {
	return false // TODO: find a *StatusError with errors.AsType and check its Status
}

func main() {
	for _, url := range []string{
		"https://example.com/",
		"https://example.com/old",
		"https://example.com/offline",
		"https://example.org/",
	} {
		err := get(url)
		if err != nil {
			err = fmt.Errorf("sync feed: %w", err)
		}

		fmt.Printf("retry=%-5v %v\n", Retryable(err), err)
	}
}
