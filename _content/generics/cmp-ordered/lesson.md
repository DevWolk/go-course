`comparable` gives you `==`. For `<`, `>`, `<=` and `>=` use `cmp.Ordered` from the standard `cmp` package. It is a union of every integer, floating-point and string type, each with a tilde, so named types such as `type Celsius float64` satisfy it.

The `cmp` package also has three functions:

- `cmp.Compare(a, b)` returns -1, 0 or +1. That is the form `slices.SortFunc` and `slices.BinarySearchFunc` expect.
- `cmp.Less(a, b)` reports `a < b`.
- `cmp.Or(vals...)` returns the first argument that is not the zero value, or the zero value if all are.

Both `Compare` and `Less` treat a floating-point NaN as smaller than any other number, and `Compare` treats two NaNs as equal. The `<` operator returns false for any comparison with NaN, so sorting floats that may hold NaN with `<` gives an order that depends on the input.

`cmp.Or` has two common uses. It picks a default, `port := cmp.Or(os.Getenv("PORT"), "8080")`, and it chains sort keys. Each `Compare` returns 0 on a tie, so `Or` moves on to the next key:

```go
slices.SortFunc(readings, func(a, b Reading) int {
	return cmp.Or(cmp.Compare(a.Temp, b.Temp), strings.Compare(a.Room, b.Room))
})
```

You don't always need your own function. The built-ins [`min` and `max`](#/basics/integer-arithmetic) take a fixed list of ordered arguments, and `slices.Max` and `slices.Min` take a slice but panic on an empty one with `slices.Max: empty list`.

## The zero value of T

A function that may have nothing to return still has to return some `T`. Inside a generic function you cannot write `T{}` (`invalid composite literal type T`) or `nil` (`cannot use nil as T value`), because neither works for every type in the type set. Declare a variable instead:

```go
var zero T
return zero, false
```

Return a second `bool` result as well, so the caller can tell "the slice was empty" from "the largest element is 0".

## Your task

Write three helpers. The tests run them on ints, strings, `Celsius` and a named `int64` type, `Bytes`.

1. `Max` returns the largest element and true, or the zero value and false for an empty slice. Start from the first element: a slice of negative numbers has no element larger than 0.
2. `MinBy` returns the element whose `key` is smallest. On a tie it keeps the first such element. `T` is any type; only the key has to be ordered.
3. `SumBy` adds up `f(e)` for each element. Its result type `N` is constrained by `Number`, which uses `~` so that `Celsius` and `Bytes` are accepted.

The test file declares its helper `checkMax` as a generic function, so one set of checks runs for each element type.
