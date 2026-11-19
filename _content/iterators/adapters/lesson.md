An *adapter* takes an iterator and returns another one: it filters values, transforms them, or limits how many go through. The `iter` package has no adapters of its own, but they take only a few lines each, and with generics one function works for every element type.

An adapter returns a function, like any iterator. Inside it, a range loop reads the input, and `yield` passes values on:

```go
func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count == n {
				return
			}
		}
	}
}
```

Two kinds of stopping meet here:

- When the caller stops, `yield` returns `false`. The adapter returns, which leaves the `range` loop over `seq`, and that makes `seq`'s own `yield` return `false`. The stop travels back to the source, so the source does no more work and runs its cleanup.
- When the adapter itself has had enough (`Take` after `n` values), it returns from the loop the same way.

Adapters nest: `Take(Filter(lines, isSetting), 10)`. Nothing runs while you build the chain. When a loop ranges over the result, each value goes through every step before the source produces the next one, and no step builds a slice. Read a nested call from the inside out: the innermost iterator is the source.

## Your task

Write two generic adapters:

1. `Filter(seq, keep)` yields the values of `seq` for which `keep` returns `true`.
2. `Map(seq, f)` yields `f(v)` for each value `v` of `seq`. The result can have a different type: `Map` over an `iter.Seq[int]` with `strconv.Itoa` is an `iter.Seq[string]`.

The tests check the values, and they count how many values the source produced: when the caller stops after three values, the adapter must stop reading its source too. They also check that `Filter` and `Map` do no work until someone ranges over the result.

When the tests pass, press Run: `main` trims the lines of a small settings file with `Map`, drops blank lines and comments with `Filter`, and prints what is left.
