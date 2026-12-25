Most work should not wait forever. A server gives each request a few seconds; a client gives up on a slow service and tries another. A deadline is a cancellation that happens on its own at a given time.

- `context.WithTimeout(parent, 2*time.Second)` returns a context that is cancelled two seconds from now.
- `context.WithDeadline(parent, t)` does the same for a point in time `t`. `WithTimeout(parent, d)` is `WithDeadline(parent, time.Now().Add(d))`.

Both also return a `cancel` function. Call it, usually with `defer`, even when the work finishes in time: it stops the timer and releases the context at once instead of when the deadline passes. `go vet` checks these the same way as `WithCancel`.

## Why it stopped

`ctx.Err()` tells the two endings apart:

- `context.Canceled`: someone called `cancel`, or a parent was cancelled;
- `context.DeadlineExceeded`: the deadline passed.

Check them with `errors.Is`, because the function that saw the context end usually wraps the error with context of its own. A server can turn `DeadlineExceeded` into a "504 Gateway Timeout" and skip logging `Canceled` from a client that hung up.

`ctx.Deadline()` returns the deadline and `true`, or `false` when the context has none. Code can use it to decide whether a slow operation is worth starting.

## A child cannot get more time

A deadline only shortens. If the parent ends in 50 ms and you ask for an hour, the child still ends with the parent, and its `Deadline()` reports the parent's time. A function can give the work it calls less time than it got itself, never more. So the deadline set at the top, such as the request's, bounds everything below it.

## A cause

`ctx.Err()` only says *cancelled* or *deadline*. When a context ends for a reason the caller should hear about, use the `Cause` variants:

```go
ctx, cancel := context.WithCancelCause(parent)
// ...
cancel(errDisconnected)
```

`ctx.Err()` still returns `context.Canceled`, so code that checks for it keeps working, and `context.Cause(ctx)` returns `errDisconnected`. `context.WithTimeoutCause` and `context.WithDeadlineCause` take the cause up front and use it when the deadline passes. When no cause was given, `context.Cause` returns the same as `ctx.Err()`, so you can always call it.

A function that takes the context may return the cause instead of `ctx.Err()`. The HTTP client does: with the context above, `client.Do(req)` fails with `Get "http://...": watch disconnected`, and `errors.Is(err, context.Canceled)` is false for that error. A `WithTimeoutCause` context hides `context.DeadlineExceeded` in the same way. When you give a cause, check for the cause as well, or check `ctx.Err()` itself.

Run the example. `work` waits on a timer and on `ctx.Done()`, as in [Honour cancellation](#/context/honour-cancellation), and wraps `ctx.Err()` in its error. `describe` finds the reason with `errors.Is`.
