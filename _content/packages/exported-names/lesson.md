The export rule is not only about who may write `stock.counts` in source code. Every package other than your own sees your types through their exported names alone, and that includes the standard library packages you hand your values to.

Two cases come up all the time.

**Methods that satisfy another package's interface.** `fmt` checks whether a value implements `fmt.Stringer`:

```go
type Stringer interface {
	String() string
}
```

If it does, `fmt.Println` calls `String` to print the value. A method called `string` does not count: an unexported method name belongs to the package that declares it, so it can never match a method of an interface from another package. When the interface is used in a static type check, the compiler says so:

```
T does not implement a.I (unexported method m)
```

`fmt` checks at run time instead, finds no `String` method, and quietly falls back to printing the struct fields.

**Packages that read fields through reflection.** `fmt` with `%v` prints all fields, unexported ones included, because reflection can read their values. `encoding/json` only encodes and decodes exported fields and skips the rest without an error. A struct whose fields are all unexported encodes as `{}`. (`encoding/json/v2` skips them too, but reports an error for a struct with no exported field at all.) The JSON keys are the field names; a struct tag such as `` `json:"title"` `` changes a key, but only on an exported field. `go vet` reports a tag on an unexported field: `struct field title has json tag but is not exported`.

The type itself may stay unexported. `json.Marshal` of a value of an unexported type works as long as the fields it should write are exported. That is a common way to describe a file format inside a package without adding the type to the package's API.

## Your task

`Book` keeps its details in unexported fields and has a method `string`. As a result `fmt.Println(b)` prints `{The Go Programming Language Donovan and Kernighan 380}` and `json.Marshal(b)` returns `{}`.

1. Export the fields as `Title`, `Author` and `Pages`, so `json.Marshal` writes `{"Title":"...","Author":"...","Pages":380}`. Update `newBook` to match.
2. Rename the method so `fmt` uses it and prints `The Go Programming Language by Donovan and Kernighan, 380 pages`.

Press Check to run the tests.
