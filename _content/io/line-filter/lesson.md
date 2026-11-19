Each `Read` or `Write` on a file or a socket is a system call, which costs far more than copying a few bytes in memory. The `bufio` package puts a buffer in between: `bufio.Reader` reads large blocks and hands them out in small pieces, and `bufio.Writer` collects small writes and passes them on in large blocks.

## Reading lines with bufio.Scanner

`bufio.Scanner` splits input into tokens, by default lines:

```go
sc := bufio.NewScanner(r)
for sc.Scan() {
	line := sc.Text() // the line without "\n" or "\r\n"
	// use line
}
if err := sc.Err(); err != nil {
	return err
}
```

- `Scan` returns `false` both at the end of the input and on an error. The loop cannot tell them apart, so check `sc.Err()` after it. `Err` returns `nil` at a normal end, never `io.EOF`.
- `sc.Bytes()` returns the line without copying, but the slice is only valid until the next `Scan`. Copy it if you keep it. `sc.Text()` returns a new string each time.
- `sc.Split(bufio.ScanWords)` splits into words instead; `ScanRunes` and your own split functions work too.

The scanner keeps the current line in a buffer, and that buffer has a maximum size: `bufio.MaxScanTokenSize`, 64 KiB, by default. A longer line stops the scan, and `Err` returns `bufio.ErrTooLong`. A minified JSON file or a long log line easily passes 64 KiB, and a loop that does not check `Err` silently stops reading at that line.

`sc.Buffer(buf, max)` raises the limit. Call it before the first `Scan`. The largest line then has to fit in the larger of `max` and `cap(buf)`, together with its `"\n"`, so allowing lines of `n` bytes takes `max = n+1`. With `buf` set to `nil` the scanner starts small and grows the buffer up to `max` only when a line needs it. If you pass a buffer with a large capacity, that capacity becomes the limit, whatever `max` says.

For input without a sensible line limit, use `bufio.Reader.ReadString('\n')`, which grows its result as needed, and bound the total input in another way, for example with `io.LimitReader`.

## Writing with bufio.Writer

```go
bw := bufio.NewWriter(w)
fmt.Fprintln(bw, "many small writes")
if err := bw.Flush(); err != nil {
	return err
}
```

`bufio.Writer` holds the data until its buffer (4 KiB by default) is full and only then writes to `w`. Two consequences:

- Call `Flush` at the end. Whatever is still in the buffer is lost without it.
- A write error from `w` can show up on a later `Write` or only in `Flush`. After the first error the writer refuses all further writes and returns that error, so checking the error from `Flush` is enough to know that something failed.

## Your task

`Grep` copies the lines of `r` that contain `substr` to `w`. It works for short input, but:

1. Lines longer than 64 KiB stop it. Use `sc.Buffer` so lines of up to `maxLine` bytes work, and lines longer than that fail with `bufio.ErrTooLong`.
2. It ignores read errors. Return the error from `sc.Err()`.
3. It writes each line straight to `w` and ignores write errors. Write through a `bufio.Writer`, flush it at the end even when reading failed, and return write errors.

When reading and flushing can both fail, `errors.Join` from the Errors chapter returns both.
