The task: `Racer` takes two URLs, sends a GET request to each and returns the one that answers first. If neither answers within 10 seconds, it returns an error.

The code uses `net/http` before its chapter. What you need here: `http.Get(url)` sends a request and returns a response, whose body has to be closed, or an error; a server calls a *handler*, a function, for every request. [HTTP clients](#/http/client) and [Handlers](#/http/handlers) explain both.

## A test that does not depend on the internet

The obvious first test races two real websites. It is slow, it fails when the network does, and it cannot set up the case where nobody answers. The `net/http/httptest` package starts a real HTTP server on a loopback port, with a handler that the test writes:

```go
fast := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
t.Cleanup(fast.Close)
// fast.URL is something like http://127.0.0.1:41625
```

The first green measured each URL in turn with `time.Now` and `time.Since`, and returned the quicker one. That is the code you start with.

## A slow server without sleeping

A slow server could `time.Sleep(20 * time.Millisecond)` before it answers. Then the test depends on timing: on a loaded machine the "fast" server can take longer than 20ms, and the test fails once in a while for no reason. The tests here use a server that does not answer at all until the test is over:

```go
release := make(chan struct{})
s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
	select {
	case <-release:
	case <-r.Context().Done():
	}
}))
t.Cleanup(func() {
	close(release)
	s.Close()
})
```

A request to it can never win, however slow the machine is. The order in the cleanup matters: `Close` waits for requests in progress, so the handlers are released first.

Such a server also turns a design problem into a failure. The starting code waits for the first URL before it requests the second, so it waits forever for the stalled one. The tests run the racer in a goroutine and fail if it has not returned within two seconds. Without that bound, the test would hang instead of failing.

## The timeout is a parameter

The requirement says 10 seconds, and a test that waits 10 seconds for every run is too slow. The same answer as for the sleeper in the countdown: let the caller pass the duration in. `ConfigurableRacer(a, b, timeout)` takes it, and `Racer` calls it with 10 seconds. The tests where a server answers do not care about the timeout, so they call `Racer`; the tests where nobody answers call `ConfigurableRacer` with 20 and 200 milliseconds.

## Your task

Make `ConfigurableRacer` request both URLs at once and return the first answer, or an error after `timeout`.

Start each request in its own goroutine and get a channel that is closed when the URL answers:

```go
func ping(url string) chan struct{} {
	ch := make(chan struct{})
	go func() {
		resp, err := http.Get(url)
		if err != nil {
			return // no answer: leave ch open
		}
		resp.Body.Close()
		close(ch)
	}()
	return ch
}
```

The channel carries no data, so its element type is `struct{}`, and closing it is the signal. Closing never blocks, so the goroutine of the losing request ends when its request does, although nobody receives from its channel once `select` has returned. [First answer wins](#/context/first-result) explains the leak an unbuffered send would cause here, and how a context stops the losing requests early.

Then wait for whichever comes first with `select`. `time.After(timeout)` returns a channel that receives a value once `timeout` has passed, so it fits in as the third case:

```go
select {
case <-ping(a):
	return a, nil
case <-ping(b):
	return b, nil
case <-time.After(timeout):
	return "", fmt.Errorf("timed out after %v waiting for %s and %s", timeout, a, b)
}
```

All three channel expressions are evaluated when `select` starts, so both requests begin at once.

`ping` closes the channel only after an answer. A request to a port where nothing listens usually fails at once. If `ping` closed the channel then too, that server would win against every server that has to do some work first, and `ConfigurableRacer` would return its URL with a nil error. With the channel left open, `select` goes on waiting for the other URL and the timeout. The price is that the error after two failed requests says only that the time ran out. To report the reasons at once, send each result with its error on a buffered channel, as [First answer wins](#/context/first-result) does.

`measureResponseTime` is no longer needed; delete it. Run the program to see both cases against servers it starts itself.

*Adapted from the "Select" chapter of Learn Go with Tests (MIT licence).*
