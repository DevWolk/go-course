Sometimes the same answer can come from several places: mirrors of a download, replicas of a database, two DNS servers. Asking all of them at once and taking the first answer hides the slow ones. Once you have the answer, the other requests are wasted work, so cancel them.

A context fits this pattern. Derive one context for the whole operation and give it to every request. When the function returns, a deferred `cancel` tells every request that is still running to stop:

```go
ctx, cancel := context.WithTimeout(ctx, timeout)
defer cancel()
```

The same call also bounds the time. Each request gets whatever time the caller's context has left, but no more than `timeout`.

## Leaving no goroutine behind

Each request runs in its own goroutine and sends its result on a channel. Once the function returns with the first answer, nobody reads that channel any more. If it is unbuffered, every other goroutine blocks forever on its send: a goroutine leak. Each one keeps its stack and everything it refers to for the rest of the program's life. Nothing fails, so you find a leak only by looking for it, for example by counting goroutines in a test as this lesson does.

Two things prevent the leak:

- give the channel room for every result, `make(chan result, len(sources))`, so a send never blocks;
- cancel the context, so the requests that are still running stop soon instead of finishing work nobody needs.

Cancelling is enough only because every source watches its context. A goroutine that ignores its context cannot be stopped from outside; it ends only when its work ends.

A function that starts goroutines should make sure each one ends. Here each goroutine sends one result into a channel with room for it and then returns.

## When everything fails

If no source answers, the caller wants to know why. Collect the errors and return them with `errors.Join`, so `errors.Is` finds each of them. When the time runs out, each source fails with an error that wraps `context.DeadlineExceeded`, and so does the joined error.

## Your task

Write `First`. It calls every source in its own goroutine, all with one context bound by `timeout`, and returns the first successful answer. A failing source does not end the search; when every source has failed, return the joined errors. With no sources, return an error.

The tests use fake sources that wait until the test lets them answer or their context ends. After `First` returns, the tests wait up to two seconds for every source and every goroutine that `First` started to finish, and tell you which one is still running.
