The standard library and most Go code follow a few rules about where a context goes. They make a context-aware API easy to spot and keep cancellation from getting lost on the way down.

## The first parameter

A function that takes a context takes it as its first parameter, named `ctx`:

```go
func (s *Store) Report(ctx context.Context, id string) (string, error)
```

Pass it on to every call that can block or take long. A function in the middle of a call chain should not make a new context with `context.Background()`: that cuts the work below it off from the caller's cancellation and deadline. If it has no context to pass, `context.TODO()` marks the gap.

## Not in a struct

Don't keep a context in a struct field and use it from the methods:

```go
type Store struct {
	ctx context.Context // don't
}
```

A context belongs to one call: one request, one job. A struct usually lives longer and serves many calls, so the methods end up using the context of whichever call created the struct, and a caller can no longer give a single call its own deadline or cancel it. With `ctx` as a parameter, each call says which work it belongs to.

There are exceptions, and they all have the same shape: the struct is that one operation, and it ends when the context does.

- `http.Request` carries its context and returns it from `r.Context()`. A request *is* one unit of work, and the context was added to the type years after it was in wide use, when adding a parameter to every method would have broken existing code.
- An object that owns a lifetime, such as a server or a background worker, may hold the context that it creates, cancels and waits for. That context is not taken from a caller, and the object's `Close` or `Stop` ends it. Linters such as `containedctx` flag every context field, so such code says why with a `//nolint` comment.

## In the standard library

- **net/http server** ([Handlers](#/http/handlers)). `r.Context()` is cancelled when the client's connection closes, when the client cancels an HTTP/2 request, or when `ServeHTTP` returns. Pass it to everything the handler calls.
- **net/http client** ([HTTP clients](#/http/client)). `http.NewRequestWithContext(ctx, method, url, body)` ties the request to `ctx`. If `ctx` ends before the response arrives, `Do` returns an error that wraps `context.Cause(ctx)`. Without a cause that is `ctx.Err()`; with one, the error does not match `context.Canceled` or `context.DeadlineExceeded` ([Timeouts, deadlines and causes](#/context/deadlines) says more). Once the response has arrived, the context also bounds reading its body, and `Read` returns the same error.
- **os/exec.** `exec.CommandContext(ctx, name, args...)` kills the process if `ctx` ends before the command finishes. The `Cancel` field replaces the kill with something gentler, such as sending a signal, and `WaitDelay` bounds the wait for the process and its output after that.
- **os/signal.** `ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)` returns a context that Ctrl+C cancels; `defer stop()` releases it. Since Go 1.26, `context.Cause(ctx)` then says which signal arrived. Created in `main`, it is the root that the rest of the program receives, so Ctrl+C stops the work cleanly.
- **[database/sql](#/databases/connecting)** has `QueryContext` and `ExecContext`, and **net** has `Dialer.DialContext`. A method with a `Context` suffix is the context-aware form of an older one.

Run the example. It starts a test server in the same program with `httptest.NewServer` ([Testing handlers with httptest](#/http/httptest)). The client gives up after 50 ms on a handler that needs 5 seconds. The client's `Do` returns an error that matches `context.DeadlineExceeded`. On the server the connection closes, `r.Context()` is cancelled, and `Store.Report`, which got the request's context, stops at once with `context.Canceled`: the server only knows that the client went away, not why.
