A wrapper is the most common Writer you will write yourself: a type that holds another `io.Writer`, passes each `Write` on and does something on the side, such as counting, limiting, logging or remembering the first error. Because the wrapper is an `io.Writer` too, it fits anywhere: `fmt.Fprintf`, `io.Copy`, `json.NewEncoder`, a logger.

The contract from [Readers and writers](#/io/readers-and-writers) decides what such a wrapper returns:

- Return the `n` that the inner writer returned, not `len(p)`. The inner writer may have written less, and then it also returned an error.
- Return the inner error as it is. The caller may check it with `errors.Is`, as you saw in the Errors chapter.
- When the wrapper itself writes less than `len(p)`, it must return an error that says why.

```go
func (w *wrapper) Write(p []byte) (int, error) {
	n, err := w.inner.Write(p)
	w.seen += n // bytes that really went through
	return n, err
}
```

A writer that drops data on purpose may return `len(p), nil`: it accepted the bytes and decided not to keep them. `io.Discard` works this way. That is a choice for logs and diagnostics where losing the end of the text is fine. When the caller needs to know, return an error.

## Your task

1. `CountingWriter` counts `len(p)` and ignores what `W` returned. Make it count only the bytes `W` accepted and return `W`'s `n` and `err`.
2. `LimitedWriter` lets everything through. Make it pass at most `Max` bytes to `W`, as its doc comment describes. A write that would cross the limit writes the part that fits and returns that count with `ErrLimit`; after that, writes return `0, ErrLimit`. If `W` fails, return `W`'s `n` and error.

Then run the program: `io.Copy` stops at the first write error, and returns how much it copied and `ErrLimit`.
