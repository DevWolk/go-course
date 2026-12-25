A *pipeline* is a chain of stages connected by channels. Each stage receives values from the previous one, does some work, and sends results to the next. The stages run concurrently, so while one value is being transformed the next one is already being produced.

A stage is a function that takes an input channel and returns an output channel. It starts a goroutine that does the work, and returns at once:

```go
func Map[T, U any](ctx context.Context, in <-chan T, f func(T) U) <-chan U {
	out := make(chan U)

	go func() {
		defer close(out)
		// receive from in, send f(v) on out
	}()

	return out
}
```

The stage that creates a channel is the one that sends on it and closes it. Closing says "no more values", so the next stage's `for v := range in` loop ends. A receiver never closes a channel: a sender would panic on its next send.

## Fan-out and fan-in

When one stage is slow, run several copies of it that read from the same channel. Each value goes to exactly one of them, so the work is spread out. This is *fan-out*. The results now come out on several channels, in no particular order.

*Fan-in* combines several channels into one. Start one goroutine per input that forwards its values to a shared output channel, and close the output after all of them have finished:

```go
var wg sync.WaitGroup

for _, in := range ins {
	wg.Go(func() { /* forward from in to out */ })
}

go func() {
	wg.Wait()
	close(out)
}()

return out
```

The `wg.Wait()` runs in its own goroutine. Called directly, it would block the function before it returns `out`, and nobody would be reading `out` yet. Closing `out` before every forwarder has finished would make the next send panic: `send on closed channel`. That holds when the context ends too, so close `out` after `wg.Wait()` in every case, never directly after `ctx.Done()`.

## Stopping early

A pipeline must also stop when its consumer loses interest: the user cancelled, a later stage failed, or the first result was enough. If the consumer just stops reading, every stage before it blocks on its next send, and those goroutines leak ([Timeouts and goroutine leaks](#/concurrency-patterns/timeouts-and-leaks)).

The fix is to make every blocking operation in a stage also wait on `ctx.Done()`:

```go
select {
case out <- v:
case <-ctx.Done():
	return
}
```

This applies to receives too. If the previous stage does not close its channel when the context ends, a plain `for v := range in` blocks forever. Receive inside a `select` instead:

```go
select {
case v, ok := <-in:
	if !ok {
		return // in is closed
	}
	// use v
case <-ctx.Done():
	return
}
```

The consumer then cancels the context, and every stage returns and closes its output in turn.

## Your task

`Generate` is done. Complete the other two stages:

1. `Map` already works while everybody keeps reading, but it ignores `ctx`. Make both its receive from `in` and its send on `out` give up when `ctx` is done.
2. `Merge` returns a closed channel. Make it forward every value from every input to `out`, close `out` once all inputs are closed, and stop all its goroutines when `ctx` is done.

`main` fans out over three `Map` stages and fans in with `Merge`. Several tests check that no goroutine is left running after `ctx` is cancelled, by counting goroutines before and after as [Timeouts and goroutine leaks](#/concurrency-patterns/timeouts-and-leaks) described; those tests take about a second when they fail.
