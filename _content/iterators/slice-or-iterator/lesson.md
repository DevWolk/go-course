Iterators are new enough that it is tempting to return one from every function that produces several values. Most of the time a slice is still the better result. Choose by what the caller needs to do with the values.

## Return a slice when

- **The values are already in memory, or you build all of them anyway.** A function that reads a small JSON file and returns the records gains nothing from an iterator.
- **The caller needs more than one pass, or random access.** A slice has `len`, indexing, `slices.Sort`, `slices.Index` and `slices.Equal`, can be ranged over any number of times and kept for later. An iterator offers none of that until the caller collects it into a slice.
- **The result is all or nothing.** With `iter.Seq2[T, error]` the error can arrive after the caller has already used half the items. When partial results would be wrong, collect everything, check for errors, and return either a complete slice or an error.
- **The values must be sorted or checked as a whole**, for example for duplicates. That needs all of them at once.

A slice is also easier to test and debug: it prints with `fmt`, compares with `slices.Equal`, and encodes to JSON.

## Return an iterator when

- **The sequence is large, unbounded or expensive per item, and callers often stop early**: search results, the first N matches, lines of a large file, pages from an API.
- **The producer must clean up**: close a file, finish a request. The iterator owns the resource from the first value to the last, and `defer` inside it runs whether the loop ends or breaks.
- **You chain steps**, such as filtering, transforming and limiting, and don't want a slice between each pair of steps.
- **A type should hide how it stores its elements.** `All` on a tree lets callers range over it without a slice copy and without knowing the layout.

The two convert easily: `slices.Collect(seq)` makes a slice from an iterator, and `slices.Values(s)` makes an iterator from a slice. A caller is never stuck with your choice, so pick the simpler one for the common case.

## Things to watch in an iterator

- **The loop body runs inside your iterator.** If the iterator holds a mutex while it calls `yield`, and the body calls a method that takes the same mutex, the program deadlocks. Copy what you need under the lock, release it, then yield from the copy. The MCP Go SDK does this in `Server.Sessions`: it copies its session list under its lock and returns `slices.Values` of the copy.
- **Say whether the iterator can be used again.** An iterator over a collection walks it again on each loop. An iterator over a stream that cannot be rewound is *single-use*; its doc comment should say so. `strings.SplitSeq` is documented as returning a single-use iterator.
- **Say what happens when the collection changes during the walk.** Taking a copy first, as `Sessions` does, makes the answer simple: the loop sees the elements as they were when the copy was made.
