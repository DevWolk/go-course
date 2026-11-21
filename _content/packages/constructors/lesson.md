Unexported names let a package make promises about its values. If a type's fields are unexported, code in other packages cannot set them, so the package's own functions decide every value the fields can hold. A *constructor*, an exported function that checks its input and returns a ready value, is then the only way to get anything other than the zero value.

```go
t, err := temp.NewCelsius(-300) // error: below absolute zero
u := temp.Temperature{kelvin: -500} // does not compile in another package
```

Three shapes come up.

**Exported type, unexported fields.** Callers can name the type, declare variables and fields of it, and call its methods, but cannot reach inside. `time.Time`, `regexp.Regexp` and `strings.Builder` are built this way. This is the usual choice.

**Unexported type behind an exported interface.** The constructor returns an interface, and the concrete type stays hidden. `errors.New` returns an `error` whose concrete type is the unexported `*errors.errorString`. Use this when callers only need the behaviour and you want to be free to return different types.

**Exported function returning an unexported type.** It compiles, and a caller can still write `v := pkg.New()`, but callers cannot write the type's name, so they cannot declare a field, a parameter or a `var` of that type. Prefer one of the first two shapes.

## Make the zero value useful

Anyone can still write `var t temp.Temperature` or `temp.Temperature{}`: unexported fields only stop other packages from choosing the values. So decide what the zero value means. Here it is absolute zero, which is a valid temperature, so no method has to guard against it. When the zero value cannot work, as with `stock.Inventory` and its `nil` map in [A package is a directory](#/packages/packages), say so in the type's comment ("Create one with New") and make the methods fail clearly rather than corrupt state.

## Your task

`Temperature` stores kelvins in an exported field, and `NewCelsius` accepts any number.

1. Make the field unexported, and update the methods to use the new name.
2. Make `NewCelsius` return an error, together with the zero `Temperature`, when `c` is below `AbsoluteZero`, infinite or NaN.

Watch out for NaN: every comparison with NaN is false, so `c < AbsoluteZero` lets it through. `math.IsNaN` and `math.IsInf` check for those values.

Here the type and its tests share package `main`, so nothing would stop the tests from setting the field. They check the type with reflection instead, and otherwise use `Temperature` only through its exported names, as another package would.
