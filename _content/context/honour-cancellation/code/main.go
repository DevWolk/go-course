package main

import (
	"context"
	"fmt"
	"time"
)

// Drain receives jobs and passes each one to handle until jobs is closed.
// It returns how many jobs it handled.
//
// When ctx is cancelled or its deadline passes, Drain stops before the next
// job, even while it is waiting for one, and returns ctx.Err(). It takes no
// more jobs from the channel, but it handles a job it has already received.
func Drain(ctx context.Context, jobs <-chan string, handle func(string)) (int, error) {
	n := 0

	// TODO: stop when ctx is done, and return ctx.Err().
	for job := range jobs {
		handle(job)
		n++
	}

	return n, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	jobs := make(chan string, 2)
	jobs <- "resize photo"
	jobs <- "send email"
	// jobs stays open: nobody sends more, and nobody closes it.

	n, err := Drain(ctx, jobs, func(job string) { fmt.Println("handled:", job) })
	fmt.Println(n, "jobs handled, error:", err)
}
