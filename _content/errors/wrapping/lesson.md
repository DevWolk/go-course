An error from deep inside a program often lacks what the reader needs. `strconv.Atoi: parsing "ten": invalid syntax` does not say which file or which setting held "ten". Each function that passes the error up knows a little more, and can add it:

```go
if err != nil {
	return nil, fmt.Errorf("%s line %d: %w", name, i+1, err)
}
```

The `%w` verb prints the error like `%v`, and also keeps the original error inside the new one. The new error has an `Unwrap() error` method that returns the original, so the errors form a chain. The final message reads from the outermost caller on the left down to the original cause on the right:

```
app.conf line 2: retries: strconv.Atoi: parsing "ten": invalid syntax
```

Because the cause is still in the chain, code higher up can ask about it with `errors.Is` and `errors.AsType`, which [Sentinel errors and errors.Is](#/errors/sentinel-errors) and [Error types and errors.AsType](#/errors/error-types) cover. With `%v` instead of `%w`, only the text is copied and the chain ends there.

When you add context:

- Say what this function was doing or which input it worked on, then `: %w`.
- Don't repeat what the inner error already says. Errors from `os.Open` already contain the file name.
- If you have nothing to add, `return err` is fine.
- A wrapped error becomes part of what your function promises: callers may start to check for it. If the cause is a detail you may change later, such as which library you use underneath, format it with `%v` so callers get the text only.

The example walks the chain with `errors.Unwrap`, which removes one layer at a time, and prints the type of each layer. Try changing one `%w` to `%v` and run it again.
