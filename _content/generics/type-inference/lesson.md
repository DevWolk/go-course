The two lessons before showed a generic function with one type parameter, `Index[T comparable]`, and a generic list type. The rest of this chapter goes further: how the compiler works out type arguments, how constraints describe sets of types, generic types with methods, and when generics are the wrong tool.

A function can have several type parameters, and each has a constraint:

```go
func Convert[To, From ~int | ~int64 | ~float64](v From) To
```

`To, From` share one constraint here, like `a, b int` share a type in an ordinary parameter list. The constraint `~int | ~int64 | ~float64` is the subject of the next lesson.

## Type inference

When you call a generic function you rarely write the type arguments. The compiler infers them from the types of the ordinary arguments: `Both("a", "b")` makes `T` a `string`. A function literal is an argument too, so its parameter and result types also count.

Inference has limits:

- **A type parameter that appears only in the result** cannot be inferred. `Decode` in the example, which reads [JSON](#/everyday/json-xml-base64), is such a function: `Decode([]byte(...))` fails with `in call to Decode, cannot infer T`. Write the type argument: `Decode[config](data)`.
- **Untyped constants** take part. If they are of different kinds, as in `Both(1, 2.5)`, Go 1.21 and later pick the type that the expression `1 + 2.5` would have, `float64`.
- **Partial type arguments.** You can give the first type arguments and let the compiler infer the rest, but not the other way round. `Convert[float64](3)` sets `To` and infers `From` as `int` from the constant 3. So put the type parameters a caller must write first.

## Constraints can tie type parameters together

`Filter[S ~[]E, E any]` uses a pattern from the standard `slices` package. `S` is "any slice type whose elements are `E`". When you call `Filter(team, keep)` with `team` of type `Names`, the compiler infers `S = Names` from the argument and then `E = string` from the constraint `~[]E`. The result has type `Names`, so it keeps the `String` method. With the simpler signature `Filter[E any](s []E, ...) []E` the result would be a plain `[]string`.

## Instantiation without a call

`Filter[Names]` with no call gives an ordinary function value of type `func(Names, func(string) bool) Names`; the compiler infers `E` here too. A generic function has to be instantiated before you can store it: `g := Filter` fails with `cannot use generic function Filter without instantiation`. When the variable has a function type, that type supplies the type arguments, so `var keep func(Names, func(string) bool) Names = Filter` compiles. An argument and a result work the same way: `Filter` can be passed to a parameter, or returned as a result, of that function type. Since Go 1.27 it also works in the other places where a generic function meets a function type: a conversion such as `F(Filter)`, a struct field, an element of a slice, array or map, and a channel send.

Run the example and compare each `%T` line with the comment above it.
