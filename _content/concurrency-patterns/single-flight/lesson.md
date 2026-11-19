A cache saves repeated work, but it has a weak moment: when a popular key is missing, every caller that asks for it at that moment misses, and each of them starts the same slow load. Ten requests arriving together trigger ten identical calls to the database or the sign-in server. The fix is *single-flight*: the first caller loads, and the others wait for that one load and share its result.

## One value: a mutex and a second check

garminctl keeps one Garmin Connect access token. When it has expired, several requests may notice at once, and only one of them should exchange it for a new one. `bearer` does this with a mutex that is held while the token is refreshed. In simplified form:

```go
if !token.expired() {
	return token, nil
}

c.refreshMu.Lock()
defer c.refreshMu.Unlock()

// Another caller may have refreshed the token while this one waited.
if token := c.current(); !token.expired() {
	return token, nil
}

return c.refresh(ctx)
```

The first caller takes the lock and refreshes. The others block in `Lock`. When they get the lock, they check again, find a fresh token and return it without a second refresh. The second check is what makes this work: without it, each waiter would refresh again in turn.

Holding a lock during a network call is usually a mistake ([Mutex, RWMutex, atomics and the race detector](#/concurrency-patterns/locks-and-atomics)), but here every waiter needs exactly that result, so there is nothing else they could do in the meantime.

## Many keys: a record per load in progress

A cache with many keys cannot hold one lock during a load: a slow load of one key would block requests for every other key. Instead, keep a record of each load in progress, and hold the mutex only to look at and change the maps:

```go
type call struct {
	done  chan struct{} // closed when the load has finished
	value string
	err   error
}
```

`Get` then does this under the lock:

1. If the value is cached, return it.
2. If a `call` for the key is in progress, unlock and wait with `<-cl.done`, then return `cl.value` and `cl.err`.
3. Otherwise create a `call`, store it, unlock, and run the load without the lock. Afterwards lock again, remove the `call`, cache the value if there was no error, unlock, and `close(cl.done)`.

Closing a channel wakes every goroutine that is receiving from it, so one `close` releases all waiters. The Go memory model guarantees that what the loading goroutine wrote before `close` is visible to a goroutine whose receive returned because of that `close`, so the waiters can read `cl.value` and `cl.err` without the lock.

Some decisions to make in a real cache:

- An error goes to everyone who waited for that load, but it is not cached, so the next `Get` tries again. Caching errors for a short time protects a struggling server; that is a separate decision.
- If the load panics, `close(cl.done)` never runs and the waiters hang. Close it in a `defer` if the load can panic.
- A waiter blocked on `<-cl.done` cannot give up. To support cancellation, wait in a `select` with `ctx.Done()`. And if the load uses the first caller's context, that caller's cancellation fails the load for everyone sharing it.

The `golang.org/x/sync/singleflight` package implements the sharing part, without the cache: `Group.Do(key, fn)` runs `fn` once for all concurrent callers with the same key, `DoChan` returns a channel for use in a `select`, and `Forget` makes the next call start a new load.

## Your task

`Cache.Get` caches values, but concurrent calls for a missing key all call `load`. Track the loads in progress so that:

1. concurrent `Get` calls for one key run `load` once and all return its result;
2. an error is returned to everyone who waited for that load, and the next `Get` calls `load` again;
3. a slow load of one key does not block `Get` for other keys.

The tests count calls of `load` with an `atomic.Int32`, as garminctl's test of `bearer` counts token exchanges.
