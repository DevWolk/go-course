A *data race* happens when two goroutines access the same variable at the same time and at least one of them writes. The result is undefined: a counter loses increments, a reader sees half of a struct update, and a map written from two goroutines may stop the program with `fatal error: concurrent map writes`. The Tour's `sync.Mutex` is the usual fix. This lesson covers how to organize it and two alternatives.

## Keep the lock with the data

A mutex protects data only if every access takes it. That is easiest when the mutex and the data it guards sit in one struct, the fields are unexported, and only the struct's methods touch them:

```go
type Stats struct {
	mu     sync.Mutex     // guards the fields below
	byPath map[string]int
	last   string
}
```

Put the mutex directly above the fields it guards and say so in a comment. Fields that change together, such as `byPath` and `last`, belong under the same lock, so no reader sees one updated without the other. Don't return the map or a pointer into it from a method: the caller would then read it without the lock.

Hold a lock for as short a time as possible and never across slow work such as a network call: every other goroutine that needs the lock waits that long too. Copy what you need under the lock, unlock, then do the slow part.

Structs that hold a `Mutex`, `RWMutex`, `WaitGroup` or `Once` must not be copied after first use, because the copy has its own lock state. Use pointer receivers. `go vet` reports copies, for example "passes lock by value".

## RWMutex: many readers, few writers

`sync.RWMutex` lets any number of goroutines hold `RLock` at the same time, while `Lock` waits until it is the only holder. It can pay off when reads are much more common than writes and each read holds the lock for a while. For short critical sections a plain `Mutex` is simpler, and an `RWMutex` is not automatically faster: measure before switching.

Two traps, both from the `RWMutex` documentation: you cannot upgrade an `RLock` to a `Lock` (the goroutine waits for itself), and a goroutine must not take `RLock` twice, because a writer waiting between the two calls blocks the second one.

## Atomics for single values

For a single counter or flag, `sync/atomic` is enough. Since Go 1.19 the package has typed values: `atomic.Int32`, `atomic.Int64`, `atomic.Uint64`, `atomic.Bool` and `atomic.Pointer[T]`. Their zero value is ready to use, and every access goes through a method (`Load`, `Store`, `Add`, `Swap`, `CompareAndSwap`), so plain reads and writes cannot happen by accident.

`CompareAndSwap(old, new)` sets the new value only if the current one is still `old`, and reports whether it did. Out of many goroutines that try the same swap, exactly one succeeds; the example uses that to let one goroutine start a job.

Atomics make one variable safe. They do not keep two variables consistent with each other: if a rule involves several fields, use a mutex.

## The race detector

Go can find data races for you. Build or test with `-race`:

```
go test -race ./...
```

The compiler then instruments every memory access, and the program reports when two goroutines touched the same variable without synchronization between them and at least one wrote. A report starts with `WARNING: DATA RACE` and shows both stacks and where each goroutine was started. A program that found a race exits with status 66.

It only finds races that actually happen during the run, so it needs tests that exercise the concurrent paths. The Go blog's introduction to it says it does not report false positives, so treat every report as a real bug. It costs memory and time (the documentation says 5-10x and 2-20x for a typical program) and, on Linux and Windows, needs cgo and a C compiler (on macOS it does not, since Go 1.20), so run it in tests and CI rather than in production builds.

In this course, Check runs the tests with `-race` for the exercises whose code several goroutines run, such as those in this chapter. Such a test can fail with `WARNING: DATA RACE` although every result is right: read the two stacks in the report and find what should order the two accesses. The first such check takes longer, because the standard library is compiled once more for the race detector. Where the detector is not available, the tests run without it and the output says so. Run does not use it, so start `go run -race .` in a terminal to check a program.
