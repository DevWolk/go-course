Because so many types are Readers and Writers, the `io` package can offer small pieces that combine them. Each piece takes Readers or Writers and returns another one, so they nest.

## Moving data

`io.Copy(dst, src)` reads from `src` and writes to `dst` until `src` returns `io.EOF`. It returns the number of bytes copied and the first error, and `io.EOF` is not an error here: a complete copy returns `nil`. When `src` has a `WriteTo` method or `dst` has a `ReadFrom` method, `Copy` lets them do the work, which can avoid the intermediate buffer (copying between files, for example).

`io.ReadAll(r)` reads everything into one slice. That is fine for data you control. For data from outside, such as an HTTP body or an uploaded file, it reads as much as the other side sends, and a large body can use up memory. Put a limit in front:

```go
data, err := io.ReadAll(io.LimitReader(r, max+1))
if err != nil {
	return nil, err
}
if len(data) > max {
	return nil, errors.New("too large")
}
```

`io.LimitReader(r, n)` returns `io.EOF` after `n` bytes, so on its own it cuts a large body short without telling you. Asking for one byte more than you accept makes the difference visible: if you got `max+1` bytes, the input was too long. In an HTTP server, `http.MaxBytesReader` does the same job and returns an error itself.

## Fan-out and fan-in

- `io.MultiWriter(w1, w2, ...)` writes everything to each writer in turn. A common use: save a file and compute its hash in one pass, `io.Copy(io.MultiWriter(file, hash), src)`. Every `hash.Hash` (`sha256.New()`, `crc32.NewIEEE()`) is a Writer whose `Write` never fails. If one of the writers returns an error, that write stops there and the error is returned.
- `io.TeeReader(r, w)` returns a Reader: everything read from it is also written to `w`. Use it when the consumer wants a Reader, for example a decoder, and you want a copy or a hash of what it read.
- `io.MultiReader(r1, r2, ...)` reads `r1` to its end, then `r2`, and so on, like one stream. It can put back a header you already read, or join several parts.

## Connecting a writer to a reader

Sometimes one function produces data by writing to a Writer and another consumes it by reading from a Reader. `io.Pipe()` connects the two without holding the whole data in memory:

```go
pr, pw := io.Pipe()
go func() {
	err := produce(pw)     // writes to pw
	pw.CloseWithError(err) // nil: the reader sees io.EOF
}()
return consume(pr)         // reads from pr
```

The pipe has no buffer: each `Write` blocks until reads have taken all of its bytes. So the writer and the reader must run in different goroutines; with both in one goroutine, the first `Write` blocks forever. The writer must close its end, or the reader waits forever. `CloseWithError(err)` hands `err` to the reader, and with `nil` the reader gets `io.EOF`.

Run the example and compare its output with each call.
