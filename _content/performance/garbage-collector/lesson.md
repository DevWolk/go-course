Go frees memory on the heap by itself. The *garbage collector* (GC) finds the values that the program can still reach and gives back the memory of all others. This lesson shows what it does, how to set it, and why a program can still use more memory than it needs.

## What it does

A collection starts from the *roots*, which are the package variables and the stacks of all goroutines. It follows every pointer from there and marks what it finds. Everything unmarked is garbage. Most of this happens while the program runs; the program stops only for moments at the start and at the end of the marking. Values are never moved, so a pointer stays the same.

Two things follow:

- One collection costs time in proportion to the memory that is *in use*, above all to the pointers in it. Garbage itself costs little.
- How often collections run depends on how fast the program allocates. Fewer allocations mean fewer collections ([Fewer allocations](#/performance/fewer-allocations)).

## GOGC: memory against time

After each collection the GC sets a goal for the size of the heap and starts the next collection in time to finish before the heap reaches it. With the default `GOGC=100`, the goal is the memory in use plus 100%, about twice as much. `GOGC=400` leaves room for four times as much garbage and collects about a quarter as often. `GOGC=25` does the opposite.

`GOGC` is an environment variable, read when the program starts. `debug.SetGCPercent` from `runtime/debug` changes it while the program runs, as the example does.

## GOMEMLIMIT: an upper bound

With `GOGC=100` a program that suddenly uses twice as much also needs twice the room for garbage. In a container with a fixed amount of memory, the operating system then ends the program, although much of the memory was garbage. `GOMEMLIMIT=900MiB`, or `debug.SetMemoryLimit`, tells the runtime to stay below a total. When the program gets close, the GC runs more often than `GOGC` asks for.

- The default is no limit. Go does not read the limit of a container by itself. Set `GOMEMLIMIT` 5–10% below it, because the runtime does not count all memory, for example not that of C libraries.
- The limit is soft. If the values in use need more, the program goes over the limit instead of stopping.
- Too low a limit makes the GC run all the time. Go gives it at most half of the CPU time in this case, so the program becomes slow but does not stand still.
- `GOGC=off` together with a limit collects only when the limit gets near. That suits a program that has its machine or container to itself.

Most programs need neither setting.

## Memory that stays in use

The GC frees what the program *cannot* reach. It does not know what the program will never look at again.

**A small slice keeps the whole array.** A slice points into its array, and the array stays as long as any slice of it does ([Slices are like references to arrays](#/arrays-and-slices/slices-are-like-references-to-arrays)). A function that reads a file and returns 16 bytes of it as `data[:16]` keeps the whole file in memory. Return a copy with `bytes.Clone(data[:16])` or `slices.Clone`. A substring keeps its whole string in the same way; `strings.Clone` copies it. Copy when the small piece lives much longer than the large one, not everywhere.

**A queue made with `q = q[1:]` keeps its removed elements.** They are still in the array. If they are pointers or hold pointers, set `q[0] = nil` first, or remove the element with `slices.Delete`, which clears the places it frees.

**A map does not shrink.** `delete` and `clear` remove the entries, but the map keeps its memory for new ones. If a map was once huge, copy what is left into a new map. A map used as a cache that nothing is ever deleted from grows until the memory is full.

**A goroutine that never ends** keeps everything it refers to ([Timeouts and goroutine leaks](#/concurrency-patterns/timeouts-and-leaks)).

## Reading the numbers

`runtime/metrics` gives access to the runtime's own measurements by name:

```go
sample := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
metrics.Read(sample)
fmt.Println(sample[0].Value.Uint64())
```

Some useful names: `/gc/heap/live:bytes` is what the last collection found in use, `/gc/cycles/total:gc-cycles` counts the collections, and `/memory/classes/total:bytes` is all memory the runtime got from the operating system. Older code calls `runtime.ReadMemStats`, which fills a large struct with similar numbers and stops all goroutines while it does so.

Without changing the program, `GODEBUG=gctrace=1` prints a line for each collection. This one is from the example:

```
gc 100 @0.134s 4%: 0.016+0.13+0.020 ms clock, 0.050+0.040/0.046/0+0.061 ms cpu, 98->99->51 MB, 100 MB goal, 0 MB stacks, 0 MB globals, 3 P
```

It is collection number 100, and so far the GC took 4% of the CPU time. The two pauses took 0.016 and 0.020 ms. The heap held 98 MB at the start and 99 MB at the end, of which 51 MB were in use. The goal was 100 MB.

## The example

Run it. It keeps 16 bytes from each of 50 files of 1 MiB, first as slices and then as copies, and prints how much memory is in use after a collection. Then it holds 50 MiB, makes 1 GiB of garbage with several settings, and counts the collections. The counts differ a little from run to run.

`runtime.KeepAlive` marks the last use of a value. Without it, the GC could free the headers before the program measures.
