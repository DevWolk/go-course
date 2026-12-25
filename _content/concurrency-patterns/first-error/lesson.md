`sync.WaitGroup` waits for goroutines but knows nothing about their errors. A common need is: run several tasks concurrently, and if any of them fails, stop the others and report that failure. Downloading the parts of one file is an example: once one part fails, the file is lost and the other downloads only waste bandwidth.

Three things are needed:

1. A context shared by all tasks, which is cancelled when the first task fails. Each task passes it to whatever it calls, so the others stop soon after.
2. The first error, kept safely while several goroutines may fail at the same moment.
3. A `Wait` that waits for all tasks and returns that first error.

The first error is the one to report. After cancellation the other tasks usually fail too, but only with `context.Canceled` or a wrapper around it: consequences, not causes. If you need every error instead, collect them and combine them with `errors.Join` ([Several errors at once: errors.Join](#/errors/joining-errors)).

## context.WithCancelCause

`context.WithCancelCause` (Go 1.20) works like `WithCancel`, but its cancel function takes an error:

```go
ctx, cancel := context.WithCancelCause(parent)

cancel(err)        // cancel with a reason
ctx.Err()          // context.Canceled, as always
context.Cause(ctx) // err
```

`ctx.Err()` still reports `context.Canceled`, so existing code that checks for it keeps working. `context.Cause(ctx)` returns the error passed to the first `cancel` call; later calls change nothing. `cancel(nil)` sets the cause to `context.Canceled`. Code deep inside a task can then log why it was stopped, not only that it was.

## Keeping only the first error

Several goroutines may return errors at the same moment, so storing the error needs synchronization. Either a mutex with a check:

```go
g.mu.Lock()
if g.err == nil {
	g.err = err
	g.cancel(err)
}
g.mu.Unlock()
```

or a `sync.Once`, whose function runs only for the first caller. Store the error and cancel in the same step, so the error `Wait` returns and the context's cause are the same.

A `Group` handles returned errors only: a panic in one of the functions ends the whole program ([Panic or return an error?](#/errors/panic)).

`Wait` reads the error after `wg.Wait()` returns. Every write happened in a goroutine that has finished, so the read needs no lock.

## errgroup

This is what the `errgroup` package in `golang.org/x/sync` provides, and that package is the usual choice in real projects. Its `WithContext` returns a `Group` and a context; the context is cancelled when a function passed to `Go` first returns an error, or when `Wait` returns. It also has `SetLimit`, which bounds the number of goroutines like [the worker pool](#/concurrency-patterns/worker-pool). The `golang.org/x` modules are part of the Go project but not of the standard library, so this course builds the core of `errgroup` from `sync` and `context`.

## Your task

Complete `Group`:

1. In `Go`, when `f` returns an error, store it if it is the first one and cancel the context with it as the cause.
2. In `Wait`, after all functions have returned, cancel the context (also when there was no error, so nothing keeps waiting on it) and return the first error.

Run `main`: one download fails after 100ms, a 2-second download stops at once, and `Wait` returns after about 100ms. With the starting code it returns `nil` after 2 seconds.
