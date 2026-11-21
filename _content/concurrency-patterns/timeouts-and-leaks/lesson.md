## Timeouts with select

To stop waiting after some time, add a timer channel to the `select`:

```go
select {
case v := <-results:
	return v, nil
case <-time.After(2 * time.Second):
	return "", errors.New("timed out")
}
```

`time.After(d)` returns a channel that receives the time once `d` has passed. It is short for `time.NewTimer(d).C`. With `NewTimer` you keep the `*Timer` and can call `Stop` to cancel it or `Reset` to start it again.

Older code and advice prefer `NewTimer` with `defer t.Stop()` because, before Go 1.23, a timer was not garbage-collected until it fired: a loop calling `time.After(time.Hour)` thousands of times kept thousands of timers alive. Go 1.23 changed this: unreferenced timers are collected even if they never fired or were stopped, and `Reset` and `Stop` no longer leave a stale value in the channel. Go 1.23 to 1.26 applied the new behaviour only when the main module's `go.mod` said `go 1.23` or later; since Go 1.27 it always applies, and the `asynctimerchan` setting that brought back the old behaviour is gone. The `time.After` documentation now says there is no reason to prefer `NewTimer` when `After` will do.

`NewTimer` is still the right choice when you need its methods: `Stop` to cancel a timer that should not fire, or `Reset` to reuse one timer in a loop. `receiveUntilIdle` in the example resets one timer after each message instead of creating a new timer per message. Where you have a `context.Context`, prefer its deadline over a separate timer: `context.WithTimeout` cancels everything that uses the context, not just one `select`.

## Goroutine leaks

A goroutine that never ends is a *leak*. Its stack and everything it references stay in memory, and a leak in a function called per request grows until the process runs out of memory. The usual cause is a goroutine blocked on a channel operation that can never complete:

- it sends on a channel that nobody will receive from again, like `leakyLookup` in the example after it times out, the case [First answer wins](#/context/first-result) showed;
- it receives from a channel that nobody will send to or close, for example `for v := range ch` when the producer forgot `close(ch)`;
- it waits on `ctx.Done()` of a context that is never cancelled.

As in that lesson, the fix for `leakyLookup` is a buffer of one: the goroutine's single send always succeeds, and the value is garbage-collected with the channel if nobody reads it. In general, when you start a goroutine, know how it will end, and make every blocking operation in it also wait on `ctx.Done()` or on a channel that the owner closes.

## Finding leaks in tests

`runtime.NumGoroutine()` returns how many goroutines exist. A test can record it before calling the code and compare afterwards. Two details make this reliable:

- Goroutines that are about to finish need a moment to exit. Poll for a while (the example polls every 10ms for up to a second) and fail only if the count stays high.
- Other tests running at the same time change the count. Don't call `t.Parallel` in such a test.

Go 1.27 made the `goroutineleak` profile generally available. It lists goroutines blocked on a channel or lock that no running goroutine can reach any more, so nothing can ever wake them. `pprof.Lookup("goroutineleak").WriteTo(os.Stderr, 1)` from `runtime/pprof` runs the search and prints their stacks; a program that imports `net/http/pprof` serves the same at `/debug/pprof/goroutineleak`. It needs no count before and after, so it works on a long-running program too, but it misses a goroutine whose channel is still reachable, for example through a global variable.

Go 1.25 added the `testing/synctest` package ([Revisiting time, with testing/synctest](#/testing/synctest)). `synctest.Test(t, f)` runs `f` in a "bubble" with its own fake clock and fails the test if goroutines started inside the bubble are still blocked when `f` returns. The fake clock also means sleeps and timeouts in the test take no real time.

Run the example. Each lookup times out after 20ms. The three goroutines of `leakyLookup` stay blocked on their send; the three of `lookup` exit when `slowLookup` returns.
