[Readers](#/common-interfaces/readers) introduced `io.Reader`. Most I/O in Go goes through it and its counterpart `io.Writer`:

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}
```

Files, network connections, HTTP bodies, compressors, hashes and in-memory buffers all implement one or both. Code written against these two interfaces works with all of them, as long as both sides keep the contract that the `io` package documents.

## Reading

`Read` fills some of `p` and returns how many bytes it put there.

- `n` can be smaller than `len(p)` even when more data is coming. A network read returns what has arrived so far. Never assume one `Read` fills the buffer.
- `n > 0` and `err != nil` can come from the same call. Process the `n` bytes first, then look at `err`. A loop that checks `err` first loses the last bytes of some readers; the example shows this with `iotest.DataErrReader`, which returns the final bytes together with `io.EOF`.
- `io.EOF` means the data ended normally. `Read` returns `io.EOF` itself, never wrapped, so `err == io.EOF` is the documented check. Any other error is a real failure.
- A `Read` that returns `0, nil` means "nothing this time". Readers should avoid it, and a loop should simply call `Read` again.

You seldom write that loop yourself. `io.ReadAll` reads to the end, `io.Copy` moves everything to a Writer, and `io.ReadFull(r, buf)` reads exactly `len(buf)` bytes. `ReadFull` returns `io.EOF` when no bytes came at all and `io.ErrUnexpectedEOF` when the data stopped part-way, which is how a parser tells "no more records" from "a cut-off record".

## Writing

`Write` writes `p` and returns how many bytes it wrote.

- If `n < len(p)`, `err` must not be `nil`. A writer may not quietly write less than it was given. `io.Copy` checks this and reports `io.ErrShortWrite` when a writer breaks the rule, as `halfWriter` in the example does.
- `Write` must not change the bytes in `p`, and must not keep `p` after it returns: the caller is free to reuse the slice. Copy the bytes if you need them later.

## Writers that keep the data

Two types collect bytes in memory:

- `strings.Builder` builds a string. Its `Write` methods always return a `nil` error, and `String()` returns the result.
- `bytes.Buffer` is a Writer and a Reader at once: you write at the end and read from the front. It is handy in tests, both as the source a function reads and as the place where its output lands.

Both work with `fmt.Fprintf`, which takes any `io.Writer`.

The example implements a small Reader, compares a wrong and a right read loop, and shows `ReadFull`, a short write and the two in-memory writers.
