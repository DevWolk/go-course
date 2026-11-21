Before `main` runs, Go initializes every package of the program. Run the example and compare the output with these rules.

**Imported packages come first.** A package is initialized only after all the packages it imports, so `config` is ready before anything in `main` uses it. A package that several others import is initialized once.

**Package-level variables are initialized in dependency order.** Go picks the earliest declared variable whose initializer does not depend on a variable that is still uninitialized. `total` is declared first but uses `price` and `qty`, so the order is `price`, `qty`, `total`. Variables that do not depend on each other keep their declaration order. A cycle (`var a = b` and `var b = a`) is a compile error: `initialization cycle for a`.

**Then the `init` functions run.** A function named `init` with no arguments and no results runs once, after all the variables of its package have their values. A package may have any number of `init` functions, even several in one file; they run in the order they appear. When they are spread over several files, the go command passes the files to the compiler sorted by name, so `a.go` runs before `b.go`. `init` cannot be called or referred to: writing `init()` anywhere in your code gives `undefined: init`.

**Then `main` runs.** `go test` builds a different program, but it initializes the packages the same way before the first test starts.

## Importing for side effects

Sometimes a package is imported only for what its `init` does. Package `image/png` has an `init` function that registers the PNG format with package `image`. A program that reads images through `image.Decode` without using `png` directly imports it with the blank identifier, so the compiler does not reject an unused import:

```go
import (
	"image"
	_ "image/png" // registers the PNG decoder with package image
)
```

Without that line, `image.Decode` on a PNG file returns `image: unknown format`. The same pattern registers `database/sql` drivers. A file that uses `//go:embed` with a `string` or `[]byte` variable imports `_ "embed"` for a similar reason: the package name never appears in the code, but the import has to be there.

## Keep initialization small

Code in `init` and in package-level initializers runs in every program and every test binary that imports the package, whether or not it needs the result. It cannot return an error, so a failure can only panic or be ignored. It is also hard to test, because it has already run by the time a test starts.

So keep it to work that cannot fail and needs no outside input: building a lookup table, compiling a fixed regular expression. Do not read files, environment variables or flags, or connect to a network there. Do that in `main`, or in a constructor that returns an error. For something expensive that not every caller needs, initialize it on first use with `sync.Once` or `sync.OnceValue` ([Doing something once](#/concurrency-patterns/once)).
