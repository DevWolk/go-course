Go 1.23 added iterator functions to the `slices` and `maps` packages. They connect slices and maps to anything that takes or returns an `iter.Seq` or `iter.Seq2`.

Producers, which return an iterator:

| Function | Yields |
|---|---|
| `slices.All(s)` | index and value (`Seq2`) |
| `slices.Values(s)` | values (`Seq`) |
| `slices.Backward(s)` | index and value, from the last element to the first (`Seq2`) |
| `maps.All(m)` | key and value (`Seq2`) |
| `maps.Keys(m)` | keys (`Seq`) |
| `maps.Values(m)` | values (`Seq`) |

Consumers, which take an iterator and build a slice or a map:

| Function | Returns |
|---|---|
| `slices.Collect(seq)` | a new slice with the values in order |
| `slices.Sorted(seq)` | a new slice with the values sorted; `slices.SortedFunc` takes a comparison function |
| `maps.Collect(seq2)` | a new map from the key-value pairs |

To range over a slice or a map you don't need any of these; a plain `range` does it. They matter when you combine things: pass a slice to a function that takes an `iter.Seq`, or collect an iterator's output into a slice.

## Sorted map keys

Map iteration order is not specified and can differ from one loop to the next. `maps.Keys` inherits that order. When output must be the same every time (printing, tests, a file you write), sort the keys first:

```go
for _, k := range slices.Sorted(maps.Keys(m)) {
	fmt.Println(k, m[k])
}
```

Before iterators this took a loop that appended the keys to a slice and then a call to `slices.Sort`.

## Functions on plain slices

Many functions in `slices` (added in Go 1.21) work on slices directly and have nothing to do with iterators. The ones you will use most:

- `slices.Sort(s)` sorts in place; `slices.SortFunc(s, cmp)` takes a function that returns a negative number, zero or a positive number, as `cmp.Compare` and `strings.Compare` do. `slices.SortStableFunc` keeps equal elements in their original order.
- `slices.Index(s, v)` returns the first index of `v` or -1; `slices.IndexFunc` takes a predicate.
- `slices.Contains(s, v)` and `slices.ContainsFunc(s, f)` report whether any element matches.
- `slices.Clone`, `slices.Equal`, `slices.Reverse`, `slices.Max`, `slices.Min`.

`maps` has `maps.Clone`, `maps.Copy`, `maps.Equal` and `maps.DeleteFunc`, and `maps.Insert` adds the pairs of an `iter.Seq2` to an existing map.

## Iterators elsewhere in the standard library

`strings.SplitSeq` and `strings.FieldsSeq` (Go 1.24) yield the parts of a string one at a time without building a slice of them; `strings.Lines` yields lines. `bytes` has the same functions for `[]byte`.

Run the example. The first lines are in alphabetical order on every run, although the map's own order is not fixed.
