The Tour showed goroutines, channels, `select` and `sync.Mutex`. This chapter covers the patterns built from them that come up in real programs: waiting for a group of goroutines, initializing something once, sharing state, limiting how much runs at once, cancelling work, collecting errors, and finding goroutines that never end.

The first question after starting goroutines is how to wait until they are done. `main` does not wait: when it returns, the program exits and the goroutines with it. A channel works for one goroutine, but for a group the standard tool is `sync.WaitGroup`, a counter of running tasks:

```go
var wg sync.WaitGroup

for i, url := range urls {
	wg.Go(func() {
		sizes[i] = fetch(url)
	})
}

wg.Wait()
```

`wg.Go(f)`, added in Go 1.25, adds one to the counter, runs `f` in a new goroutine and subtracts one when `f` returns. `wg.Wait()` blocks until the counter is zero.

Code written before Go 1.25 does the same with `Add` and `Done`:

```go
wg.Add(1)
go func() {
	defer wg.Done()
	sizes[i] = fetch(url)
}()
```

Call `Add` before the `go` statement. If the goroutine calls `Add` itself, `Wait` may run first, see a zero counter and return before the work has started. Since Go 1.25, `go vet` reports an `Add` inside the new goroutine: "WaitGroup.Add called from inside new goroutine". `wg.Go` makes this mistake impossible, so prefer it in new code.

A few rules:

- Everything a goroutine wrote before it finished is visible after `Wait` returns. The example reads `sizes` after `Wait` without a lock for that reason.
- Each goroutine writes a different element of `sizes`. Separate elements are separate variables, so this needs no lock. Writing the same element, or appending to the same slice, from several goroutines is a data race ([Mutex, RWMutex, atomics and the race detector](#/concurrency-patterns/locks-and-atomics)).
- Since Go 1.22 every loop iteration has its own `i` and `url`, so the closures can use them directly.
- A `WaitGroup` must not be copied after first use. Pass it by pointer if a helper needs it; `go vet` reports copies.
- A panic in any goroutine ends the whole program. A `recover` in the function that calls `wg.Wait` does not stop it, only one in the goroutine itself ([Panic or return an error?](#/errors/panic)). The documentation of `wg.Go` says that its function must not panic.
- The function passed to `wg.Go` returns nothing. To collect errors, see [The first error cancels the rest](#/concurrency-patterns/first-error).

Run the example. The three calls of `fetch` take 100ms each: run concurrently they finish in about 100ms instead of 300ms.
