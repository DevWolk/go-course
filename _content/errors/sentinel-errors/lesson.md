Sometimes the caller needs to know which failure happened so it can react: answer "not found" instead of a generic failure, try again later, or stop a loop. The simplest way to make a failure recognizable is a *sentinel error*: a package-level variable that the package returns and callers compare against.

```go
var ErrNotFound = errors.New("not found")
```

The standard library has many: `io.EOF`, `fs.ErrNotExist`, `sql.ErrNoRows`, `context.Canceled`. By convention the name starts with `Err`, or `err` when it is not exported.

Check for a sentinel with `errors.Is`:

```go
if errors.Is(err, ErrNotFound) {
	// answer 404
}
```

`errors.Is` follows the chain that `%w` builds, so it still matches after other functions have added context. `err == ErrNotFound` only compares the outermost error and stops matching as soon as someone wraps it. Comparing the text from `err.Error()` is worse: messages change, and a check for "not found" also matches unrelated errors that happen to contain those words.

To add context and keep the sentinel in the chain, wrap it:

```go
return fmt.Errorf("user %q: %w", id, ErrNotFound)
```

An exported sentinel is part of your package's API. Once callers check for it, you have to keep returning it in the same situations. Export one only for a failure that callers need to tell apart from other failures.

## Your task

`Reserve` takes items out of a stock map. The package declares two sentinels, `ErrUnknownItem` and `ErrOutOfStock`, but `Reserve` does not use them properly, and `StatusCode` compares errors with `==`.

1. In `Reserve`, return errors that wrap the right sentinel with `%w` and name the item, for example `reserve kiwi: unknown item`.
2. In `StatusCode`, use `errors.Is`, so a sentinel is found even when it is wrapped.

Press Check to run the tests. Each test case has a name, and a failing case says what it expected.
