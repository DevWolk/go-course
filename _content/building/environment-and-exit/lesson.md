## Environment Variables

[Environment variables](https://en.wikipedia.org/wiki/Environment_variable)
are a universal mechanism for [conveying configuration
information to Unix programs](https://www.12factor.net/config).
Let's look at how to set, get, and list environment variables.

```go
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
```

To set a key/value pair, use `os.Setenv`. To get a
value for a key, use `os.Getenv`. This will return
an empty string if the key isn't present in the
environment.

```go
os.Setenv("FOO", "1")
fmt.Println("FOO:", os.Getenv("FOO"))
fmt.Println("BAR:", os.Getenv("BAR"))
```

`os.Getenv` cannot tell a variable that is missing
from one that is set to an empty string. The second
result of `os.LookupEnv` reports whether the key is
present.

```go
if _, ok := os.LookupEnv("BAR"); !ok {
	fmt.Println("BAR is not set")
}
```

Use `os.Environ` to list all key/value pairs in the
environment. This returns a slice of strings in the
form `KEY=value`. You can `strings.SplitN` them to
get the key and value. Here we print all the keys.

```go
	fmt.Println()
	for _, e := range os.Environ() {
		pair := strings.SplitN(e, "=", 2)
		fmt.Println(pair[0])
	}
}
```

Running the program shows that we pick up the value
for `FOO` that we set in the program, but that
`BAR` is not set.

The program prints:

```
FOO: 1
BAR: 
BAR is not set
```

The list of keys in the environment will depend on your
particular machine.

```
TERM_PROGRAM
PATH
SHELL
...
FOO
```

If we set `BAR` in the environment first, the running
program picks that value up. The commands in this lesson
are for each example as a program of its own; in the
editor they share one program.

```
$ BAR=2 go run environment-variables.go
FOO: 1
BAR: 2
...
```

## Exit

Use `os.Exit` to immediately exit with a given
status.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
```

`defer`s will _not_ be run when using `os.Exit`, so
this `fmt.Println` will never be called.

```go
defer fmt.Println("!")
```

Exit with status 3.

```go
	os.Exit(3)
}
```

Note that unlike e.g. C, Go does not use an integer
return value from `main` to indicate exit status. If
you'd like to exit with a non-zero status you should
use `os.Exit`.

 If you run `exit.go` using `go run`, the exit
will be picked up by `go` and printed.

```
$ go run exit.go
exit status 3
```

By building and executing a binary you can see
the status in the terminal.

```
$ go build exit.go
$ ./exit
$ echo $?
3
```

Note that the `!` from our program never got printed.
