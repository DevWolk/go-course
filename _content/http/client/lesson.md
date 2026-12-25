The other side of `net/http` is the client. `http.Get(url)` is one line, and in a service it hides three problems: it has no timeout, it gives the caller no way to cancel, and its answer is easy to misuse.

## A client with a timeout

`http.Get` uses `http.DefaultClient`, whose `Timeout` is zero: no limit. A server that accepts the connection and never answers keeps the call waiting forever. Make your own client and set `Timeout`:

```go
client := &http.Client{Timeout: 10 * time.Second}
```

The timeout covers the whole exchange: connecting, redirects and reading the body. A `Client` keeps open connections for reuse and is safe for concurrent use, so create one and share it rather than making one per request.

## A request with a context

`Timeout` is one limit for every request. A context carries the caller's own limit or cancellation, such as an incoming request that the client gave up on. Build the request with the context and send it with `Do`:

```go
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
if err != nil {
	return err
}
req.Header.Set("Accept", "application/json")

resp, err := client.Do(req)
```

When the context ends, `Do` returns at once with an error that wraps `context.Cause(ctx)`; reading `resp.Body` fails the same way. Usually the cause is `context.DeadlineExceeded` or `context.Canceled`, and `errors.Is` finds it. If the context was made with `WithCancelCause` or `WithTimeoutCause` and has a cause of its own ([Timeouts, deadlines and causes](#/context/deadlines)), `errors.Is` finds that cause and neither of the two. `ctx.Err()` still returns one of them, so check it when you need to know whether the context ended.

A request stopped by the client's `Timeout` also matches `context.DeadlineExceeded`, and its message says `Client.Timeout exceeded`.

## Always close the body

If `Do` returns no error, `resp.Body` is open and you must close it, even when you do not read it. While the body is open, its connection stays tied to it, and the client may not be able to reuse the connection for the next request. Close it with `defer` right after the error check, before any other `return`:

```go
resp, err := client.Do(req)
if err != nil {
	return err
}
defer resp.Body.Close()
```

## Check the status code

A response with status 404 or 500 is still a response: `Do` returns it with a `nil` error. The error only reports that no HTTP answer arrived at all. Check `resp.StatusCode` yourself before you trust the body. An error page can be valid JSON that decodes into your type with nonsense values, as one of the tests shows.

Return an error type that carries the status, such as `StatusError` in the exercise, so callers can tell "not found" from "server down" with `errors.AsType`.

## Limit what you read

The server decides how big the body is. Wrap it in `io.LimitReader(resp.Body, n)` before decoding. `LimitReader` ends with `io.EOF` after `n` bytes, so a body that is too long shows up as a decode error. To report "too large" explicitly, read `n+1` bytes and check the length.

## Your task

`FetchUser` uses `client.Get` and trusts the answer. Fix it:

1. Build the request with `http.NewRequestWithContext` and send it with `client.Do`.
2. Close the body.
3. Return a `*StatusError` for any status other than 200, before decoding.
4. Read at most `maxResponse` bytes.

The tests run a fake service with `httptest.NewTestServer`; its `Client` reaches it over an in-memory network, and `srv.URL` is `http://example.com`. Two of them use a fake `Transport` instead, a `RoundTripper` that answers without any network: one checks that the body is closed, the other that at most `maxResponse` bytes are read.
