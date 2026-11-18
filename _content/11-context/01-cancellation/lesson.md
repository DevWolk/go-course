A server handles a request by calling functions, which call other functions, start goroutines, query a database and call other services. If the client hangs up, or the request runs out of time, all of that work should stop: nobody will read its result. The functions involved belong to different packages and know nothing about each other, so they need a shared way to hear "stop now". The `context` package provides it.

A `context.Context` carries three things across API boundaries and between goroutines:

- a cancellation signal: "the caller no longer needs this work";
- an optional deadline: "stop at this time";
- request-scoped values, such as a request ID (a later lesson).

A function that does slow or blocking work takes a context as its first parameter and passes it on to everything it calls:

```go
func loadOrder(ctx context.Context, id string) (Order, error) {
	row := db.QueryRowContext(ctx, "SELECT ... WHERE id = ?", id)
	...
}
```

## Where a context comes from

Every context is derived from a root:

- `context.Background()` is the root for `main`, for tests and for the top of a program's work. It is never cancelled and has no deadline and no values.
- `context.TODO()` is the same empty context under another name. Use it where a function needs a context but the caller has none yet, as a marker to fix later.

Never pass `nil` as a context. Calling a method on a nil `Context` panics. Pass `context.TODO()` if you have nothing better.

In a server you rarely make a root yourself: an HTTP handler gets its context from `r.Context()`, and the server cancels it when the client goes away.

## Cancelling

`context.WithCancel(parent)` returns a child context and a `cancel` function. Calling `cancel`:

- closes the channel that `ctx.Done()` returns, so every goroutine waiting on it wakes up;
- makes `ctx.Err()` return `context.Canceled` (it returns `nil` while the context is live);
- cancels every context derived from this one.

Cancelling goes down the tree, never up: cancelling a child leaves its parent running. The code that receives a context can watch it but cannot cancel it. Only the code that called `WithCancel` holds `cancel`.

Calling `cancel` more than once is harmless. *Not* calling it is a leak: the package documentation says the child and its children are kept until the parent is cancelled. For a long-lived parent, such as a server's base context, that can be the life of the program. So call `cancel` on every path, usually with `defer` right after the call:

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()
```

`go vet` checks this. Its `lostcancel` check reports a discarded cancel function (`ctx, _ := context.WithCancel(...)`) with "the cancel function returned by context.WithCancel should be called, not discarded, to avoid a context leak", and a return that skips it with "this return statement may be reached without using the cancel var".

Run the example. `count` sends numbers until its context is cancelled, then returns `ctx.Err()` so the caller can see why it stopped. The second part shows that cancellation goes from parent to child only.
