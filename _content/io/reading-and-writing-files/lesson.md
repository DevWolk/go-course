## Reading Files

Reading and writing files are basic tasks needed for
many Go programs. First we'll look at some examples of
reading files.

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)
```

Reading files requires checking most calls for errors.
This helper will streamline our error checks below.

```go
func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
```

Perhaps the most basic file reading task is
slurping a file's entire contents into memory.

```go
path := filepath.Join(os.TempDir(), "dat")
dat, err := os.ReadFile(path)
check(err)
fmt.Print(string(dat))
```

You'll often want more control over how and what
parts of a file are read. For these tasks, start
by `Open`ing a file to obtain an `os.File` value.

```go
f, err := os.Open(path)
check(err)
```

Read some bytes from the beginning of the file.
Allow up to 5 to be read but also note how many
actually were read.

```go
b1 := make([]byte, 5)
n1, err := f.Read(b1)
check(err)
fmt.Printf("%d bytes: %s\n", n1, string(b1[:n1]))
```

You can also `Seek` to a known location in the file
and `Read` from there.

```go
o2, err := f.Seek(6, io.SeekStart)
check(err)
b2 := make([]byte, 2)
n2, err := f.Read(b2)
check(err)
fmt.Printf("%d bytes @ %d: ", n2, o2)
fmt.Printf("%v\n", string(b2[:n2]))
```

Other methods of seeking are relative to the
current cursor position,

```go
_, err = f.Seek(2, io.SeekCurrent)
check(err)
```

and relative to the end of the file.

```go
_, err = f.Seek(-4, io.SeekEnd)
check(err)
```

The `io` package provides some functions that may
be helpful for file reading. For example, reads
like the ones above can be more robustly
implemented with `ReadAtLeast`.

```go
o3, err := f.Seek(6, io.SeekStart)
check(err)
b3 := make([]byte, 2)
n3, err := io.ReadAtLeast(f, b3, 2)
check(err)
fmt.Printf("%d bytes @ %d: %s\n", n3, o3, string(b3))
```

There is no built-in rewind, but
`Seek(0, io.SeekStart)` accomplishes this.

```go
_, err = f.Seek(0, io.SeekStart)
check(err)
```

The `bufio` package implements a buffered
reader that may be useful both for its efficiency
with many small reads and because of the additional
reading methods it provides.

```go
r4 := bufio.NewReader(f)
b4, err := r4.Peek(5)
check(err)
fmt.Printf("5 bytes: %s\n", string(b4))
```

Close the file when you're done (usually this would
be scheduled immediately after `Open`ing with
`defer`).

```go
	f.Close()
}
```

As a program of its own, the example runs like this. In
the editor it shares one program with the next example.

```
$ echo "hello" > /tmp/dat
$ echo "go" >>   /tmp/dat
$ go run reading-files.go
hello
go
5 bytes: hello
2 bytes @ 6: go
2 bytes @ 6: go
5 bytes: hello
```

Next we'll look at writing files.

## Writing Files

Writing files in Go follows similar patterns to the
ones we saw earlier for reading.

```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
```

To start, here's how to dump a string (or just
bytes) into a file.

```go
d1 := []byte("hello\ngo\n")
path1 := filepath.Join(os.TempDir(), "dat1")
err := os.WriteFile(path1, d1, 0644)
check(err)
```

For more granular writes, open a file for writing.

```go
path2 := filepath.Join(os.TempDir(), "dat2")
f, err := os.Create(path2)
check(err)
```

You can `Write` byte slices as you'd expect.

```go
d2 := []byte{115, 111, 109, 101, 10}
n2, err := f.Write(d2)
check(err)
fmt.Printf("wrote %d bytes\n", n2)
```

A `WriteString` is also available.

```go
n3, err := f.WriteString("writes\n")
check(err)
fmt.Printf("wrote %d bytes\n", n3)
```

Issue a `Sync` to flush writes to stable storage.

```go
check(f.Sync())
```

`bufio` provides buffered writers in addition
to the buffered readers we saw earlier.

```go
w := bufio.NewWriter(f)
n4, err := w.WriteString("buffered\n")
check(err)
fmt.Printf("wrote %d bytes\n", n4)
```

Use `Flush` to ensure all buffered operations have
been applied to the underlying writer.

```go
check(w.Flush())
```

`Close` can report that data did not reach the file, so
check its error after writing. A plain `defer f.Close()`
is fine for a file you only read, but here it would drop
that error. A function that returns an error can keep both
`defer` and the error from `Close`, as `save` does in
[Several errors at once: errors.Join](#/errors/joining-errors).

```go
check(f.Close())
```

`os.Create` empties a file that exists. To add to the
end instead, open the file with `os.O_APPEND`.
`os.O_CREATE` creates the file if it is missing.

```go
	f, err = os.OpenFile(path2, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	check(err)
	n5, err := f.WriteString("appended\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n5)
	check(f.Close())
}
```

Try running the file-writing code.

The program prints:

```
wrote 5 bytes
wrote 7 bytes
wrote 9 bytes
wrote 9 bytes
```

Then check the contents of the written files.

```
$ cat /tmp/dat1
hello
go
$ cat /tmp/dat2
some
writes
buffered
appended
```
