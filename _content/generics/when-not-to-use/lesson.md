Type parameters add a layer that every reader has to work through. They pay for it when the same code really runs on several types. In other cases a plain type or an interface is clearer.

## Start with concrete code

Write the function for the one type you have. Make it generic when a second type needs exactly the same code, not before. A type parameter that only ever gets one type argument costs readability and gives nothing back.

## If you only call methods, take an interface

```go
func Count(r io.Reader) (int, error)              // clear
func Count[R io.Reader](r R) (int, error)         // the same, with more syntax
```

Both accept every type with a `Read` method. The generic form adds nothing: the body can still only call `Read`. The Go blog post "When To Use Generics", written for Go 1.18, also notes that a type parameter is generally not faster than an interface, so speed is no reason to switch.

A type parameter helps when the caller's type has to come back out, or when it fixes the element type of a slice, map or channel: `Sorted` returns a `[]T`, not a `[]any`; `JoinAll` accepts a `[]Celsius` without a conversion loop.

## If each type needs different code, use methods

When the code differs by type, put it in a method of each type and accept an interface. A generic function cannot switch on its type parameter directly: `switch v.(type)` on a `T` fails with `cannot use type switch on type parameter value v`. The workaround, `switch any(v).(type)`, compiles, but it is a sign that the function is not generic: each case is its own implementation, and a type the switch does not list gets no compile-time error.

## Generic data structures and slice helpers are the good cases

The previous lessons covered the cases where generics fit best:

- containers that only store and return values: `Set`, `Cache`, lists, trees;
- functions on slices, maps and channels that don't depend on the element type: `Map`, `GroupBy`, `slices.Index`;
- one shared algorithm with a small constraint: `Max` with `cmp.Ordered`, `Sum` with a numeric union.

For a container that needs to compare elements, prefer a comparison function (`func(a, b T) int`, like `slices.SortFunc`) over a constraint that requires a `Compare` method. Every type can be paired with a function; only types you control can get a method.

## Generic type aliases

Since Go 1.24 an alias declaration can have type parameters:

```go
type Set[T comparable] = map[T]struct{}
```

`Set[int]` is then just another name for `map[int]struct{}`, not a new type, so it has no methods of its own. The main use is moving a generic type to another package without breaking callers: the old package keeps `type List[T any] = newpkg.List[T]`.

## Summary

- Type inference covers most calls; write type arguments when a type parameter appears only in the result.
- A constraint is an interface that describes a type set; `~` lets named types in.
- `comparable` gives `==`, `cmp.Ordered` gives `<`, and `cmp.Compare`, `cmp.Less` and `cmp.Or` cover sorting and defaults.
- Methods of a generic type keep the type's constraints; a stricter requirement goes into a function.
- `var zero T` is the zero value of any type parameter.
- Use generics for code that is the same for every type. Use an interface when only behaviour matters, and a concrete type when there is one type.
