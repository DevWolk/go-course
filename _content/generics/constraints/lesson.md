A constraint is an interface. In a constraint, an interface describes a *type set*: the types that may be used as the type argument. Inside the generic function you may use only the operations that every type in the set supports.

## Unions and the tilde

A union lists types with `|`:

```go
type Number interface {
	~int | ~int64 | ~float64
}
```

`int` alone means exactly `int`. `~int` means every type whose *underlying type* is `int`, including types you declare yourself. With `type Celsius float64`, `Celsius` is in the set of `~float64` but not in the set of `float64`. Leave the tilde out and the call `Sum([]Celsius{...})` fails:

```
Celsius does not satisfy Number (possibly missing ~ for float64 in Number)
```

Put a tilde in front of a type only if that type is its own underlying type: `~Celsius` is an error, because the underlying type of `Celsius` is `float64`.

Because every type in `Number` supports `+`, `Sum` may use `+`. `CountByte` accepts `~string | ~[]byte`: both support `len` and indexing, and both give a `byte` for `s[i]`, so the body compiles. A constraint written directly in the brackets, `[T ~string | ~[]byte]`, is short for `[T interface{ ~string | ~[]byte }]`.

An interface that contains a union or a `~` term can be used only as a constraint. `var n Number` fails with `cannot use type Number outside a type constraint: interface contains type constraints`.

## Methods in constraints

An ordinary interface such as `fmt.Stringer` works as a constraint too: `JoinAll[T fmt.Stringer]` accepts any type with a `String` method. You can combine both kinds of requirement in one interface, as `Temperature` does: the type must have underlying type `float64` **and** a `String` method. A type argument must satisfy every line of the interface.

A method constraint often needs the type itself in a method's signature. The constraint can name it through its own type parameter: `type Ordered[T Ordered[T]] interface { Less(T) bool }` is satisfied by any `T` with a method `Less(T) bool`, and `func Min[T Ordered[T]](s []T) T` can call `s[i].Less(m)`. Before Go 1.26 a generic type could not refer to itself in its own type parameter list, so older code leaves the parameter of the interface unconstrained and ties the two together in the function: `type Lesser[T any] interface { Less(T) bool }` with `func Min[T Lesser[T]](s []T) T`. You will also see the constraint written inline, `[T interface{ Less(T) bool }]`.

Why not write `JoinAll(items []fmt.Stringer, ...)`? Because a `[]Celsius` is not a `[]fmt.Stringer`; the caller would have to build a new slice and convert each element. With a type parameter, `[]Celsius` goes in as it is.

## comparable and any

- `any` is `interface{}`: every type. The body can assign, pass and return values of type `T`, but cannot compare them. `a == b` on `T any` fails with `incomparable types in type set`.
- `comparable` is every type that supports `==` and `!=`: booleans, numbers, strings, pointers, channels, and arrays and structs made of comparable types. It is the constraint for map keys and for `Index`. It does not give you `<`: that needs the ordered types of the next lesson.

Since Go 1.20, interface types such as `any` also satisfy `comparable`, because `==` is defined on interface values. The comparison can still panic at run time: `Index([]any{[]int{1}}, any([]int{1}))` compiles and panics with `comparing uncomparable type []int`.

Run the example. `Sum` and `Average` take `[]Celsius` because of the tildes.
