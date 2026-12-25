Report network IO statistics.

You are writing a [PaaS][paas], and you need a way to bill customers based on network and filesystem usage.

Create a wrapper for network connections and files that can report IO statistics.
The wrapper must report:

- The total number of bytes read/written.
- The total number of read/write operations.

## Implementation

`NewReadCounter`, `NewWriteCounter` and `NewReadWriteCounter` wrap a reader, a writer or both in a value that implements the matching interface from `interface.go`. The comments there say what each method guarantees: the tests call the methods from many goroutines at once, and the two numbers that `ReadCount` or `WriteCount` returns must always belong together. [sync.Mutex](#/concurrency/sync-mutex) and [Mutex, RWMutex, atomics and the race detector](#/concurrency-patterns/locks-and-atomics) cover what this needs.

[paas]: https://en.wikipedia.org/wiki/Platform_as_a_service

## Names the tests use

The test files are part of the same package and already declare `nopReadWriter`, `nopReader`, `nopWriter`, `readWriter`. Give your own declarations other names, or the tests do not build.
