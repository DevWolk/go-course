Functions that take a slice and a function value are a common use of type parameters. Each type parameter stands for one independent type:

```go
func Map[T, U any](s []T, f func(T) U) []U
func Reduce[T, A any](s []T, init A, f func(A, T) A) A
func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T
```

- `Map` turns each `T` into a `U`. `T` and `U` can be the same type but don't have to be.
- `Reduce` folds the slice into one value. The accumulator type `A` is separate from `T`, so you can sum the lengths of strings into an `int`.
- `GroupBy` uses the key as a map key, so `K` must be `comparable`; the elements themselves can be anything.

All type arguments come from the arguments, so calls need no brackets. The function argument is often the best source: `Map(nums, strconv.Itoa)` infers `T = int` and `U = string` from the type of `strconv.Itoa`. In `Reduce(week, 0.0, func(sum float64, a activity) float64 {...})` the accumulator type comes from the function literal; a typed argument decides the type, and an untyped constant such as `0` or `0.0` must then fit it.

A generic function can also be passed without instantiation to another generic function. The tests call `maps.EqualFunc(got, want, slices.Equal)`, and the compiler infers the type arguments of `slices.Equal` from `got` and `want` (Go 1.21 and later).

## What the standard library has

The `slices` and `maps` packages cover most everyday needs: `slices.Contains`, `slices.IndexFunc`, `slices.SortFunc`, `slices.MaxFunc`, `maps.Keys` and more. They have no `Map`, `Filter`, `Reduce` or `GroupBy`. Before you add such helpers to a project, compare a call with the loop it replaces:

```go
total := 0.0
for _, a := range week {
	total += a.Km
}
```

The loop is as short as the `Reduce` call, and readers don't have to know what `Reduce` does. Helpers pay off when the same shape repeats or when they name an idea, as `GroupBy` does.

## Your task

Implement `Map`, `Reduce` and `GroupBy`.

1. `Map` returns a slice of the same length as `s`, with `f` applied to each element in order. Allocate it once with `make([]U, len(s))`.
2. `Reduce` starts with `init` and replaces the accumulator with `f(acc, e)` for each element from left to right. The tests use subtraction, so the order matters.
3. `GroupBy` appends each element to the group of its key. Appending to `groups[k]` works even before the key exists, because a missing key gives a nil slice and `append` on a nil slice allocates.
