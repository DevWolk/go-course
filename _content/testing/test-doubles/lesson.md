Some code depends on things a test cannot control: the current time, a network service, a random number. A test that uses the real ones is slow, flaky or impossible to write: you cannot wait an hour to see a cache expire, and you cannot make a real server answer 503 on demand.

The fix is to make the dependency a parameter. The code under test asks for an interface, the program passes the real implementation, and the test passes a *test double*: a small type of its own that behaves in a way the test controls.

```go
type Clock interface {
	Now() time.Time
}
```

Keep such interfaces small, with only the methods the code calls. Then a fake takes a few lines to write. A function value, such as a field `now func() time.Time`, works too for a single method.

People use several names for test doubles. A *stub* returns fixed answers, a *fake* is a simple working implementation, and a *mock* also checks how it was called. In Go they are all ordinary types that implement an interface. You rarely need a mocking library.

## Faking the clock

A fake clock returns a time the test sets and moves only when the test says so:

```go
clock := &fakeClock{now: start}
clock.Advance(time.Hour) // an hour passes, instantly
```

For code that sleeps or uses timers, Go 1.25 added `testing/synctest`: inside `synctest.Test`, the `time` package uses a fake clock that moves forward only when every goroutine started inside the test function is blocked. [Revisiting time, with testing/synctest](#/testing/synctest) tests a timer with it.

## Faking HTTP

`net/http` has its own chapter later; [HTTP clients](#/http/client) explains requests and responses, and [Testing handlers with httptest](#/http/httptest) the test server. For this lesson it is enough that a client sends an `*http.Request` and gets an `*http.Response`.

`http.Client` sends every request through its `Transport`, an `http.RoundTripper`:

```go
type RoundTripper interface {
	RoundTrip(*http.Request) (*http.Response, error)
}
```

A test can plug in its own transport and answer requests without a network. The answer is an `*http.Response` with at least a `StatusCode` and a `Body`, which must be an `io.ReadCloser`. `io.NopCloser(strings.NewReader(s))` turns a string into one.

```go
client := &http.Client{Transport: &fakeTransport{Status: 200, Body: "v1.2.0"}}
```

The other way is `httptest.NewServer`, which starts a real HTTP server on a loopback port. The client then goes through the real network stack. Go 1.27 added `httptest.NewTestServer`, which serves over an in-memory network instead. A fake transport is simpler and faster; a test server checks more of the real path.

## Your task

`Feed` fetches a URL and keeps the body for `TTL`. It gets the time from a `Clock` and sends requests through an `*http.Client`, so a test can replace both. The tests in `main_test.go` check the caching with two doubles that you write in `main.go`:

1. `fakeClock`: `Now` returns the stored time, `Advance(d)` moves it forward by `d`.
2. `fakeTransport`: `RoundTrip` counts the request in `Requests` and returns a response with status `Status` and body `Body`.

Run the program after you have written them: `main` uses the same doubles and shows when `Feed` sends a request.
