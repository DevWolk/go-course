Every allocation costs a little time when it is made and again when the garbage collector looks at it. In a loop that runs a million times this adds up. Four habits avoid most of it. The first two cost nothing in clarity; keep the others for code that a profile points to ([Profiling](#/performance/profiling)).

## Ask for the right size at once

`append` moves the elements to a larger array each time the old one is full. If you know how many there will be, say so:

```go
paces := make([]int, 0, len(laps))
```

Appending 1000 ints to a `nil` slice takes 9 allocations and copies most elements several times. With the capacity it takes one. Mind the `0`: `make([]int, len(laps))` has 1000 elements already, and `append` adds after them. `make(map[K]V, n)` takes a size too.

## Build strings in one buffer

`s += part` copies the whole string each time ([strings.Builder](#/everyday/strings-builder)). A `strings.Builder` appends to one buffer, which has to move to a larger array from time to time, like a slice. `Grow(n)` makes room for `n` bytes in advance. If `n` is large enough, the string takes a single allocation, because `String` returns the buffer without a copy.

## Append to the caller's buffer

A function that returns a new string or slice must allocate it. A function that appends to a slice from the caller need not:

```go
func AppendLap(dst []byte, l Lap) []byte
```

The caller decides where the bytes go and can use the same buffer again. The standard library has many such functions: `strconv.AppendInt`, `strconv.AppendQuote`, `time.Time.AppendFormat`. Like `append`, they may return a different array, so always use the result: `buf = AppendLap(buf, l)`.

`fmt.Appendf` writes into a buffer too, but its arguments become interface values, which can allocate. In this exercise it makes 3 allocations per line, where `append` and `strconv.AppendInt` make none.

## Use a buffer again

`buf[:0]` is an empty slice of the same array, so what you append next overwrites the old content without an allocation:

```go
var buf []byte
for _, l := range laps {
	buf = AppendLap(buf[:0], l)
	if _, err := w.Write(buf); err != nil {
		return err
	}
}
```

This is safe only while nobody holds on to the old content. An `io.Writer` must not keep the slice it is given, so `w.Write(buf)` is fine. Storing `buf` in a slice of lines is not: all lines would show the last one. Copy the bytes in that case, for example with `string(buf)`.

## sync.Pool

A loop has an obvious place for its buffer. An HTTP handler does not: each request runs in its own goroutine. A `sync.Pool` lets them share:

```go
var buffers = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func render(w io.Writer, words []string) error {
	b := buffers.Get().(*bytes.Buffer)
	defer buffers.Put(b)

	b.Reset() // it may hold the text of an earlier call
	// write into b, then w.Write(b.Bytes())
}
```

`Get` returns something that was `Put` back earlier, or calls `New`. The pool gives no promises: the garbage collector may empty it at any time. Store pointers, because putting a `[]byte` into an `any` allocates again.

After `Put`, another goroutine may get the same buffer. Don't use it any more, and don't return a slice of it. If one unusual request makes a buffer huge, drop that buffer instead of putting it back, or the pool keeps the memory.

Don't use a pool

- for small values: an allocation of a few bytes is about as fast as the pool;
- when one goroutine can keep its own buffer, as in the loop above;
- for things that must be closed, such as connections: the pool forgets them without a call to `Close`. `database/sql` has a pool of its own for this ([Transactions and the connection pool](#/databases/transactions));
- without a measurement that shows a gain.

## Your task

The four functions are correct and allocate too much; Run prints how much. Keep their results and stay within these budgets for 1000 laps:

1. `Paces`: one allocation.
2. `Names`: one allocation.
3. `AppendLap`: none, if `dst` has room for the line.
4. `WriteLaps`: at most 50. It still returns the first error of `w.Write`.

The tests count with `testing.AllocsPerRun` ([Stack and heap](#/performance/stack-and-heap)), so they give the same answer on every machine.
