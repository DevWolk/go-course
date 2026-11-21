Usually work should stop when its caller gives up. Some work should not. A handler that has charged a card must record the payment even if the client hangs up a moment later. A program that is shutting down still has to close its files and connections, and the context that told it to shut down is already cancelled. Cleanup that runs with that context fails at once, often in a deferred call where nobody looks at the error.

## context.WithoutCancel

`context.WithoutCancel(ctx)` (Go 1.21) returns a context that keeps `ctx`'s values but not its cancellation or deadline. Its `Done()` returns `nil`, `Err()` always returns `nil` and `Deadline()` reports none, even after `ctx` is cancelled. The values matter: a request ID or trace ID stored in the context still reaches the logs of the cleanup. The example stores one with `context.WithValue`, which [Request-scoped values](#/context/context-values) explains.

Work without a deadline can hang forever, so give the detached work a limit of its own:

```go
ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
defer cancel()
```

Use it only for work that must finish. If a request starts work in a goroutine and returns, that goroutine also needs `WithoutCancel`, or the end of the request cancels it. In both cases something must still bound and own that work: a timeout, and code that waits for it during shutdown.

## context.AfterFunc

Some operations don't take a context: closing a connection, killing a process, waking a goroutine blocked on a lock. `context.AfterFunc(ctx, f)` (Go 1.21) arranges for `f` to run in its own goroutine once `ctx` is done. If `ctx` is already done, `f` starts at once.

It returns a `stop` function. Calling `stop` unregisters `f`. It returns `true` if that kept `f` from running, and `false` if `f` has already started or `stop` was called before. `stop` does not wait for `f` to finish. Call `stop` when the operation is over and `f` is no longer needed, often with `defer`.

```go
stop := context.AfterFunc(ctx, func() { conn.Close() })
defer stop()
```

Run the example. The audit record fails with the request's cancelled context and is saved with a detached one, which still carries the request ID. The last part shows when `stop` returns `true` and when it returns `false`.
