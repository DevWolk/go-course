Starting a goroutine per task is cheap, but what the tasks talk to often is not. A hundred requests at once to one server may get you rate-limited, a hundred open files may hit the process limit, and a hundred image decodes may run out of memory. Run the tasks concurrently, but cap how many are in flight.

## A buffered channel as a semaphore

A channel with capacity `n` holds at most `n` values, and a send to a full channel blocks. Use that as a counter of free slots:

```go
sem := make(chan struct{}, limit)

sem <- struct{}{}        // take a slot; blocks while limit tasks hold one
defer func() { <-sem }() // give it back
```

`struct{}` takes no memory; only the count matters. Each goroutine takes a slot before the expensive part and returns it when done, so at most `limit` run that part at the same time. The goroutines themselves are still started for every task, but a goroutine blocked on a channel costs only its small stack.

## Waiting for a slot, unless the context ends

A goroutine waiting for a slot should give up when the caller cancels. Wait on both with `select`:

```go
select {
case sem <- struct{}{}:
case <-ctx.Done():
	return ctx.Err()
}
```

When both cases are ready, for example a slot is free and the context was cancelled a moment ago, `select` picks one of them at random. The goroutine can therefore get a slot after cancellation. If the work must not start then, check `ctx.Err()` once more after taking the slot.

## Fixed workers

The other common shape starts exactly `n` goroutines that read jobs from a channel:

```go
jobs := make(chan int)

for range n {
	wg.Go(func() {
		for job := range jobs {
			process(job)
		}
	})
}

for _, j := range all {
	jobs <- j
}
close(jobs)
wg.Wait()
```

Both limit concurrency to `n`. The semaphore version is shorter when you already have one goroutine per task, and it is easy to keep results in order by index. The worker version keeps the number of goroutines at `n` even for millions of jobs, and suits a stream of jobs that arrives over time.

In both, wait for the running calls before you return, also when the context has ended. Otherwise they go on in the background and write their results while the caller already reads them. A panic in one call ends the whole program, not only that job ([Panic or return an error?](#/errors/panic)).

## Choosing the limit

The limit follows from what runs out first:

- Work that computes: `runtime.GOMAXPROCS(0)`, the number of CPUs that run Go code at the same time. More goroutines than that only take turns.
- Work that waits for something else, such as a server, a database or a disk: what the other side allows. Look for its documented number of connections or requests at once, and share it between all copies of your program.
- Work that needs much memory or a file descriptor each: the amount you have divided by the need of one task.

When no such number is known, start low, measure, and raise the limit until the total time stops falling or errors appear. Make the limit a parameter or a setting, as in `Pool`, because the right value differs between machines.

## Your task

`Pool` calls `work` for every job, but it starts them all at once and ignores `ctx`.

1. Allow at most `limit` calls of `work` at the same time, using a buffered channel as a semaphore.
2. Once `ctx` is done, don't call `work` for any more jobs. Set such a job's `Err` to `ctx.Err()`. Remember that `select` picks at random when several cases are ready.
3. Return only after every call of `work` that you started has returned.

The tests count how many calls run at once with `sync/atomic` counters, so they can tell whether the limit is kept and whether it is used. Running `main` shows six 100ms jobs with limit 2 finishing in about 300ms.
