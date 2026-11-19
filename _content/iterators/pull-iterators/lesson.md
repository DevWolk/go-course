The iterators so far are *push* iterators: the iterator runs its own loop and pushes each value into `yield`. That suits one consumer that takes values in order. It does not suit a consumer that must step through two sequences side by side, taking from one or the other depending on the values. A `range` loop can only drive one iterator at a time.

`iter.Pull` turns a push iterator into a *pull* iterator: two functions that the caller calls when it wants to.

```go
next, stop := iter.Pull(seq)
defer stop()

v, ok := next() // the next value; ok is false when the sequence is over
```

- `next` returns the next value and `true`, or the zero value and `false` once the sequence is over. Calling it again after that keeps returning the zero value and `false`.
- `stop` ends the iteration early. Inside `seq`, the pending `yield` call returns `false`, so `seq` returns and its deferred calls run before `stop` returns. You may call `stop` more than once, and after `next` has returned `false`. If `next` was never called, `seq` never started, and `stop` has nothing to end.

Call `stop` whenever you may leave before `next` reports the end. Until then `seq` is suspended in the middle of a `yield` call: its function never returns, and any cleanup it defers, such as closing a file, never happens. Write `defer stop()` right after `iter.Pull`, as for `Close` after `os.Open`.

`next` and `stop` must not be called from several goroutines at the same time. `iter.Pull2` does the same for an `iter.Seq2`; its `next` returns two values and the `bool`.

Pull iterators cost more than a range loop: `iter.Pull` runs `seq` as a coroutine and switches to it and back on every `next` call. For a loop over a slice that makes each step many times slower. Use them when you need the control, not for every loop.

## Your task

Write `Merge`, which takes two iterators whose values are in ascending order and yields all their values in ascending order. It needs one value from each input at a time:

1. Pull from both inputs and keep the current value of each.
2. Yield the smaller one (on a tie, either; both values come out) and pull the next value from that input.
3. When one input is over, yield the rest of the other.
4. Stop as soon as `yield` returns `false`, and stop both pull iterators before `Merge` returns.

The tests record, for each input, how many values it produced and whether its function returned. Stopping after a few values must leave both inputs finished, having produced only one value more than `Merge` needed from each. Collecting the inputs into slices gives the right values but fails that test.

When the tests pass, press Run: `main` merges two sorted lists of training sessions.
