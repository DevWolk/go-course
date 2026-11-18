package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

// slowLookup stands in for a call that takes longer than callers want to wait.
func slowLookup(key string) string {
	time.Sleep(200 * time.Millisecond)

	return "value of " + key
}

// leakyLookup gives up after timeout. Its goroutine then blocks forever on
// the send, because nobody will receive from ch again.
func leakyLookup(key string, timeout time.Duration) (string, error) {
	ch := make(chan string) // unbuffered: a send waits for a receiver

	go func() { ch <- slowLookup(key) }()

	select {
	case v := <-ch:
		return v, nil
	case <-time.After(timeout):
		return "", errors.New("lookup " + key + ": timed out")
	}
}

// lookup is the same with room for one value in ch. The send never blocks,
// so the goroutine exits when slowLookup returns, whether or not anyone
// still waits for the result.
func lookup(key string, timeout time.Duration) (string, error) {
	ch := make(chan string, 1)

	go func() { ch <- slowLookup(key) }()

	select {
	case v := <-ch:
		return v, nil
	case <-time.After(timeout):
		return "", errors.New("lookup " + key + ": timed out")
	}
}

// goroutinesAfter waits until at most want goroutines exist, polling for up
// to a second, and returns the last count. Goroutines that are about to
// finish need a moment to exit, so one check right away is not enough.
func goroutinesAfter(want int) int {
	deadline := time.Now().Add(time.Second)

	for {
		n := runtime.NumGoroutine()
		if n <= want || time.Now().After(deadline) {
			return n
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// receiveUntilIdle receives from msgs until nothing arrives for idle. It
// reuses one timer instead of creating a new one per message.
func receiveUntilIdle(msgs <-chan string, idle time.Duration) int {
	timer := time.NewTimer(idle)
	defer timer.Stop()

	count := 0

	for {
		select {
		case <-msgs:
			count++

			timer.Reset(idle) // restart the idle period
		case <-timer.C:
			return count
		}
	}
}

func main() {
	before := runtime.NumGoroutine()

	for _, key := range []string{"a", "b", "c"} {
		_, err := leakyLookup(key, 20*time.Millisecond)
		fmt.Println(err)
	}

	fmt.Println("goroutines leaked by leakyLookup:", goroutinesAfter(before)-before)

	before = runtime.NumGoroutine()

	for _, key := range []string{"a", "b", "c"} {
		_, err := lookup(key, 20*time.Millisecond)
		fmt.Println(err)
	}

	fmt.Println("goroutines leaked by lookup:", goroutinesAfter(before)-before)

	msgs := make(chan string)

	go func() {
		for range 5 {
			msgs <- "tick"

			time.Sleep(10 * time.Millisecond)
		}
	}()

	fmt.Println("messages before 100ms of silence:", receiveUntilIdle(msgs, 100*time.Millisecond))
}
