A *goroutine* is a lightweight thread managed by the Go runtime.

```
go f(x, y, z)
```

starts a new goroutine running

```
f(x, y, z)
```

The evaluation of `f`, `x`, `y`, and `z` happens in the current goroutine and the execution of `f` happens in the new goroutine.

Goroutines run in the same address space, so access to shared memory must be synchronized. The [`sync`](https://go.dev/pkg/sync/) package provides useful primitives, although you won't need them much in Go as there are other primitives, such as [Channels](#/concurrency/channels).

Without synchronization, two goroutines that use one variable at the same time, at least one of them writing, have a *data race*, and the result is undefined. [Mutex, RWMutex, atomics and the race detector](#/concurrency-patterns/locks-and-atomics) shows what goes wrong and how to find it.

The program ends when `main` returns; it does not wait for other goroutines. Both calls of `say` take equally long here, so the last `world` is sometimes missing from the output. [Waiting for goroutines: sync.WaitGroup](#/concurrency-patterns/waitgroup) shows how to wait.
