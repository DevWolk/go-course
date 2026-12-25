The `sync` package has two more types for shared state. Both fit a few cases only, and their documentation says so itself. Know them to read code that uses them, and reach for a mutex or a channel first.

## sync.Map

`sync.Map` is a map that several goroutines can use without a lock of your own:

| Method | What it does |
| --- | --- |
| `Load(key)` | returns the value and whether the key is there |
| `Store(key, value)` | sets the value |
| `LoadOrStore(key, value)` | returns the value that is there, or stores the new one |
| `Delete(key)` | removes the key |
| `Range(f)` | calls `f` for every entry until it returns false |

Its documentation names two cases where it can be faster than a map with a mutex, because goroutines wait for each other less:

- a key is written once and then read many times, as in a cache that only grows;
- different goroutines work on different keys.

`Hits` in the example is such a case: a host is added once, and after that `Add` only loads its counter.

In other cases a plain map with a `sync.Mutex` ([Mutex, RWMutex, atomics and the race detector](#/concurrency-patterns/locks-and-atomics)) is the better choice:

- Keys and values have type `any`. The compiler does not check them, and every read needs a type assertion.
- Each method call is safe, but two calls in a row are not one step. Between `Load` and `Store` another goroutine can store its own value, which your `Store` then overwrites. `LoadOrStore`, `LoadAndDelete` and `CompareAndSwap` do such pairs in one step. A rule that involves two keys, or the map and another field, needs a mutex.
- There is no length, and `Range` does not show the map at one moment: it can include entries stored while it runs.

## sync.Cond

A goroutine sometimes has to wait until shared state has changed: a queue is not empty, a file has grown. `sync.Cond` belongs to a mutex and lets goroutines wait for that. The one that waits:

```go
l.mu.Lock()
defer l.mu.Unlock()

for i >= len(l.lines) && !l.closed {
	l.changed.Wait()
}
```

The one that changes the state holds the same mutex and calls `Broadcast`, which wakes all waiting goroutines, or `Signal`, which wakes one:

```go
l.lines = append(l.lines, line)
l.changed.Broadcast()
```

`Wait` unlocks the mutex, waits, and locks it again before it returns. So call it only with the mutex locked, and always in a `for` loop that checks the condition. Being woken up means that something has changed, not that the condition holds now. With `if` in place of `for`, a reader that asks for line 2 of an empty log wakes up after the first `Append` and returns "no such line", although line 2 follows later.

Use `Signal` only when any one of the waiting goroutines can deal with the change. In the example every reader needs every line, so `Append` calls `Broadcast`.

## A channel instead

For most waiting a channel is simpler:

- One event that happens once, such as "ready" or "stopped": close a channel. Every receiver wakes up, also one that comes later.
- A value for one goroutine, or a queue: send on a channel.
- A limited number of tasks at once: a buffered channel, as in [Bounded concurrency: a worker pool](#/concurrency-patterns/worker-pool).

A channel also works in a `select` together with `ctx.Done()` or a timeout. `Cond.Wait` does not: to make it stop when a context ends, register a function with `context.AfterFunc` that locks the mutex and calls `Broadcast`, and check `ctx.Err()` in the loop.

A `Cond` remains useful when many goroutines wait again and again for changes of state behind one mutex, as the readers of `Log` do. A channel can be closed only once.

Neither type may be copied after first use, like the mutex.

Run the example: 100 goroutines count hits in a `sync.Map`, then three readers follow a log while it is being written.
