Cancelling a context does not stop anything by itself. It closes a channel and sets an error. Code that does the work has to look at them and stop. A function that takes a context promises to do that.

There are two places to look:

- **Between steps.** Before each step of a loop, check `ctx.Err()`. It returns `nil` while the context is live and the reason once it is done.
- **While blocked.** A goroutine waiting on a channel receive or send does not see `ctx.Err()` change. Wait in a `select` that also has a case for `ctx.Done()`, so cancellation wakes it up:

```go
select {
case job := <-jobs:
	// use job
case <-ctx.Done():
	return ctx.Err()
}
```

The same pattern replaces `time.Sleep` in code that must stay cancellable: create a `time.NewTimer`, `select` on its channel and on `ctx.Done()`, and stop the timer on the way out.

One detail catches people out. When several cases of a `select` are ready at the same time, Go picks one of them at random. If a job is already waiting in the channel and the context is cancelled too, the `select` above handles the job half of the time. That is why the check between steps matters: it makes cancellation win.

When the work stops because of the context, return `ctx.Err()`, or an error that wraps it. The caller can then tell "stopped because you asked" (`errors.Is(err, context.Canceled)`) or "ran out of time" (`errors.Is(err, context.DeadlineExceeded)`) from a real failure. Don't return `nil`: the caller would take a half-done job for a finished one.

A function that only does quick in-memory work does not need to check the context at all. Check where the work waits or takes long: loops over many items, network and disk calls, channel operations.

## Your task

`Drain` takes jobs from a channel and handles them one by one until the channel is closed. It ignores its context: once the jobs stop coming, it waits forever. Run the starting code to see it. `Drain` handles the two jobs and then blocks. Here no other goroutine is left, so the runtime stops the program with "all goroutines are asleep - deadlock!". In a server, the goroutine would just hang.

Change `Drain` so that:

1. it checks the context before each job and returns `ctx.Err()` if it is done;
2. it waits for the next job in a `select` that also watches `ctx.Done()`;
3. it handles every job it has received, even if the context is cancelled right after the receive: that job is no longer in the channel, so dropping it would lose it;
4. it still returns `nil` when the channel is closed and every job was handled.

The tests run each case several times, because a `select` that picks at random can get one run right by luck.
