## Tickers

[Timers](#/concurrency-patterns/timeouts-and-leaks) are for when you want to do
something once in the future - _tickers_ are for when
you want to do something repeatedly at regular
intervals. Here's an example of a ticker that ticks
periodically until we stop it.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
```

Tickers use a similar mechanism to timers: a
channel that is sent values. Here we'll use the
`select` statement on the channel to await the
values as they arrive every 500ms.

```go
ticker := time.NewTicker(500 * time.Millisecond)
done := make(chan bool)

go func() {
	for {
		select {
		case <-done:
			return
		case t := <-ticker.C:
			fmt.Println("Tick at", t)
		}
	}
}()
```

Tickers can be stopped like timers. Once a ticker
is stopped it won't receive any more values on its
channel. We'll stop ours after 1600ms.

```go
	time.Sleep(1600 * time.Millisecond)
	ticker.Stop()
	done <- true
	fmt.Println("Ticker stopped")
}
```

When we run this program the ticker should tick 3 times
before we stop it.

The program prints:

```
Tick at 2012-09-23 11:29:56.487625 -0700 PDT
Tick at 2012-09-23 11:29:56.988063 -0700 PDT
Tick at 2012-09-23 11:29:57.488076 -0700 PDT
Ticker stopped
```

At most one tick waits for the receiver. When handling a tick takes longer than the interval, the ticks in between are dropped, not queued: with an interval of 100ms and 250ms of work per tick, a loop handled 4 ticks in 1.1 seconds, not 11. So don't count ticks to measure time, read the clock instead. To keep up with every tick, do the slow work in another goroutine.

## Rate Limiting

[_Rate limiting_](https://en.wikipedia.org/wiki/Rate_limiting)
is an important mechanism for controlling resource
utilization and maintaining quality of service. Go
elegantly supports rate limiting with goroutines,
channels, and tickers.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
```

First we'll look at basic rate limiting. Suppose
we want to limit our handling of incoming requests.
We'll serve these requests off a channel of the
same name.

```go
requests := make(chan int, 5)
for i := 1; i <= 5; i++ {
	requests <- i
}
close(requests)
```

This `limiter` channel will receive a value
every 200 milliseconds. This is the regulator in
our rate limiting scheme.

```go
limiter := time.Tick(200 * time.Millisecond)
```

By blocking on a receive from the `limiter` channel
before serving each request, we limit ourselves to
1 request every 200 milliseconds.

```go
for req := range requests {
	<-limiter
	fmt.Println("request", req, time.Now())
}
```

We may want to allow short bursts of requests in
our rate limiting scheme while preserving the
overall rate limit. We can accomplish this by
buffering our limiter channel. This `burstyLimiter`
channel will allow bursts of up to 3 events.

```go
burstyLimiter := make(chan time.Time, 3)
```

Fill up the channel to represent allowed bursting.

```go
for range 3 {
	burstyLimiter <- time.Now()
}
```

Every 200 milliseconds we'll try to add a new
value to `burstyLimiter`, up to its limit of 3.

```go
go func() {
	for t := range time.Tick(200 * time.Millisecond) {
		burstyLimiter <- t
	}
}()
```

Now simulate 5 more incoming requests. The first
3 of these will benefit from the burst capability
of `burstyLimiter`.

```go
	burstyRequests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		burstyRequests <- i
	}
	close(burstyRequests)
	for req := range burstyRequests {
		<-burstyLimiter
		fmt.Println("request", req, time.Now())
	}
}
```

Running our program we see the first batch of requests
handled once every ~200 milliseconds as desired.

The program prints:

```
request 1 2012-10-19 00:38:18.687438 +0000 UTC
request 2 2012-10-19 00:38:18.887471 +0000 UTC
request 3 2012-10-19 00:38:19.087238 +0000 UTC
request 4 2012-10-19 00:38:19.287338 +0000 UTC
request 5 2012-10-19 00:38:19.487331 +0000 UTC
```

For the second batch of requests we serve the first
3 immediately because of the burstable rate limiting,
then serve the remaining 2 with ~200ms delays each.

```
request 1 2012-10-19 00:38:20.487578 +0000 UTC
request 2 2012-10-19 00:38:20.487645 +0000 UTC
request 3 2012-10-19 00:38:20.487676 +0000 UTC
request 4 2012-10-19 00:38:20.687483 +0000 UTC
request 5 2012-10-19 00:38:20.887542 +0000 UTC
```

Real programs usually take [`golang.org/x/time/rate`](https://pkg.go.dev/golang.org/x/time/rate), which is part of the Go project but not of the standard library. `rate.NewLimiter(rate.Every(200*time.Millisecond), 3)` has the rate and the burst of `burstyLimiter`. Its `Wait(ctx)` blocks until the next event is allowed or `ctx` is done, and `Allow()` reports at once whether one is allowed now, for a server that answers "too many requests" instead of waiting.
