A sentinel tells the caller which kind of failure happened, but carries no data. When the caller needs details, such as the HTTP status, the file path or the field that failed, define a type that implements `error`:

```go
type StatusError struct {
	URL    string
	Status int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s: HTTP %d", e.URL, e.Status)
}
```

The standard library does the same: `*fs.PathError` holds the operation, the path and the cause; `*strconv.NumError` holds the function name and the input.

Give `Error` a pointer receiver and return a pointer, `&StatusError{...}`. Then only `*StatusError` is an error, and callers have exactly one type to look for. With a value receiver both `StatusError` and `*StatusError` satisfy `error`, and a check for one of them misses the other. Since Go 1.27 `go vet`, which `go test` runs, reports this mistake where it is easy to see: `fmt.Errorf("sync: %w", p)` with a `p` of type `*StatusError` while `StatusError` itself has the `Error` method.

To find an error of a given type anywhere in the chain, use `errors.AsType`:

```go
if se, ok := errors.AsType[*StatusError](err); ok {
	fmt.Println("status", se.Status)
}
```

`errors.AsType` follows the chain like `errors.Is`. It returns the first error in the chain that has the type in the brackets, and whether it found one.

`errors.AsType` came with Go 1.26. Code written before that uses `errors.As`, and you will meet it often:

```go
var se *StatusError
if errors.As(err, &se) {
	fmt.Println("status", se.Status)
}
```

When `errors.As` finds an error that can be stored in `se`, it stores it there and returns true. The second argument is a pointer to your variable: `&se`, a `**StatusError` here. `go vet` catches the common mistake of passing `se` instead of `&se`.

If your error type has an underlying cause, add an `Unwrap() error` method that returns it. Then `errors.Is`, `errors.AsType` and `errors.As` can look past your error to the cause.

One trap: a function whose result type is `error` must return a literal `nil` when it succeeds. If it returns a `*StatusError` variable that happens to be nil, the caller gets a non-nil `error` that holds a nil pointer, and `err != nil` is true. The Go FAQ explains why.

## Your task

The program pretends to fetch URLs. `get` fails with a `StatusError` for any status outside 200-299.

1. Make `*StatusError` the only form of the error: give `Error` a pointer receiver and return `&StatusError{...}` from `get`.
2. Write `Retryable`. It reports true when the chain of `err` holds a `*StatusError` with status 429 or 500 and above, and false for anything else, including `nil`.
