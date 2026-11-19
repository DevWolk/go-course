A generic type has type parameters after its name, and every use of it supplies type arguments: `Set[string]`, `*Set[int]`. The bare name `Set` is not a type; `var s Set` fails with `cannot use generic type Set[T comparable] without instantiation`.

## Methods on a generic type

A method repeats the type's parameters in its receiver:

```go
func (s *Set[T]) Add(v T) { ... }
```

The receiver only names the parameters; it does not declare constraints. They come from the type declaration, so `T` is `comparable` inside every method of `Set`. You may rename them (`func (s *Set[E]) Len() int` compiles), but you cannot add a constraint: `func (s *Set[T cmp.Ordered]) Sorted() []T` is a syntax error.

That decides where `Sorted` goes. Sorting needs `<`, which `comparable` does not allow, and a method cannot require more of `T` than the type does. So `Sorted` is a package-level function with its own, stricter constraint: `Sorted[T cmp.Ordered](s *Set[T]) []T`. It can be called on a `*Set[string]` but not on a `*Set[point]`. The standard library uses the same split: `slices.Sort` requires `cmp.Ordered`, and `slices.SortFunc` takes a comparison function for any element type.

## Generic methods

Since Go 1.27 a method can also declare type parameters of its own, after its name. `Map` turns a set of `T` into a set of some other type `U`:

```go
func (s *Set[T]) Map[U comparable](f func(T) U) *Set[U]
```

`T` comes from the receiver, `U` from the method, and a call infers `U` from `f`: `New(1, 2, 3).Map(strconv.Itoa)` is a `*Set[string]`. The standard library has one in `math/rand/v2`: the method `(*Rand).N` matches the function `rand.N`.

Before Go 1.27 a method could not have type parameters of its own, and `Map` had to be a function, like `Sorted`: `Map[T, U comparable](s *Set[T], f func(T) U) *Set[U]`. You will see that form in older code. A generic method still cannot tighten the receiver's constraints, so `Sorted` stays a function. Interface methods cannot be generic, and a generic method does not implement an interface method. In a module whose `go.mod` says an older version, a generic method fails with `generic method requires go1.27 or later`.

## A useful zero value

`var s Set[int]` gives a `Set` whose map is nil. Reading a nil map is fine: a lookup finds nothing and `len` is 0. Writing to it panics. If `Add` creates the map when it is nil, the zero value is an empty set ready to use, the way a zero `strings.Builder` or `sync.Mutex` is ready to use.

`New` takes the first values as variadic arguments, so `New("run", "bike")` infers `T`. With no arguments nothing tells the compiler what `T` is, so the caller writes `New[int]()`.

## Your task

1. Implement `Add`, `Has` and `Len`. `Add` creates the map on first use.
2. Make `New` add the items it is given.
3. Implement `Sorted`: copy the values into a new slice and sort it with `slices.Sort`. The map's iteration order changes from run to run; the sort makes the result deterministic.
4. Implement `Map`: a new set holding `f(v)` for every value `v`. Two values with the same result give one value in the new set.
