Sometimes more than one thing fails at once: a form has three invalid fields, or two of the four files you close report an error. Returning only the first error hides the rest. `errors.Join` combines several errors into one:

```go
err := errors.Join(errName, errEmail)
```

- `nil` arguments are dropped. If every argument is `nil`, the result is `nil`, so you can collect errors without checking each one and join them at the end.
- The message has one line per joined error.
- `errors.Is` and `errors.AsType` search every joined error: `errors.Is(err, ErrMissing)` is true if any of them matches.
- A joined error has an `Unwrap() []error` method. `errors.Unwrap` only follows `Unwrap() error`, so it returns `nil` for a joined error. Use `errors.Is` and `errors.AsType` instead.

The usual shape collects errors in a slice:

```go
var errs []error
if a.Name == "" {
	errs = append(errs, fmt.Errorf("name: %w", ErrMissing))
}
// more checks
return errors.Join(errs...)
```

`errors.Join` also keeps the error from a cleanup step. Here a named result lets the deferred function add the error from `Close` without hiding the error from `Write`:

```go
func save(name string, data []byte) (err error) {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	_, err = f.Write(data)
	return err
}
```

`fmt.Errorf` can wrap more than one error too: each `%w` in the format wraps one.

## Your task

1. `Validate` stops at the first problem. Make it check every field and return all problems joined, in the order name, email, password. Keep each message as it is.
2. `CloseAll` returns as soon as one `Close` fails, so the rest stay open. Make it close every closer and return the errors of all that failed.
