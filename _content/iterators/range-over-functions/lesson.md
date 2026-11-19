A `for` loop with `range` works over slices, arrays, strings, maps and channels. Two later additions let it range over integers (Go 1.22) and over functions (Go 1.23).

## Range over an integer

`for i := range n` runs the body `n` times with `i` set to 0, 1, ..., n-1:

```go
for i := range 3 {
	fmt.Println(i) // 0, 1, 2
}
```

`n` is evaluated once, before the first iteration, so changing it in the body does not change the number of iterations. When `n` is zero or negative the body does not run. `i` has the type of `n`; for an untyped constant such as `3` it is `int`. Leave out the variable when you only need the count: `for range 4 { ... }`.

## Range over a function

A function can be the range expression if it has one of these shapes:

```go
func(yield func() bool)
func(yield func(V) bool)
func(yield func(K, V) bool)
```

Such a function is an *iterator*. It produces the values by calling `yield` once for each of them. The `iter` package names the two common shapes:

```go
type Seq[V any] func(yield func(V) bool)        // one value per step
type Seq2[K, V any] func(yield func(K, V) bool) // two values per step
```

When you write `for v := range seq { body }`, the compiler turns the loop body into a function and passes it to `seq` as `yield`. Each `yield(v)` runs the body once with that `v`. `yield` returns `true` if the loop wants more values and `false` if the body left the loop with `break`, `return` or another jump out of the loop. After `false` the iterator must return without calling `yield` again; the next lesson shows what happens if it doesn't.

Run the example and follow the prints:

- After the whole sequence, `Countdown` returns and its deferred print runs.
- On `break`, `yield` returns `false`, `Countdown` prints and returns, its deferred print runs, and only then does the code after the loop run. An iterator can rely on `defer` to clean up, for example to close a file, whether the loop finishes or stops early.
- Called by hand, `Countdown(3)` is just a function that takes a callback. The callback returns `false` on 2, and the iterator stops.

Nothing runs when you call `Countdown(5)`: it only returns a function. The values are produced one at a time while the loop asks for them, so an iterator can walk a sequence that is expensive to build, or has no end, and stop at any point.

A `Seq2` gives the loop two variables, as a slice gives an index and a value. Use it for pairs: index and value, key and value, or a value and an error ([A paginated source as an iterator](#/iterators/paginated-source)).
