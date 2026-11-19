The compiler rejects code that breaks the language rules. It accepts plenty of code that is legal but almost certainly wrong: a `Printf` verb that does not fit its argument, `string(n)` on an int, a lock copied by value. `go vet` looks for such mistakes. It runs a set of *analyzers* over the packages you name and reports what they find; it does not change your code.

```
go vet ./...                  # every package in the module
go vet -tags desktop ./...    # vet sees only the files of one build
GOOS=windows go vet ./...     # so check per-OS files with their GOOS
```

Like `go build`, vet checks only the files that the build constraints select. A mistake in `platform_windows.go` goes unnoticed by `go vet` on Linux and shows up with `GOOS=windows`.

## vet inside go test

`go test` runs a small, high-confidence part of vet before it runs any test. If one of those checks finds something, the package does not count as built and no test runs. `go help test` lists the checks for your Go version; with Go 1.27 they are atomic, bools, buildtag, directive, errorsas, ifaceassert, nilfunc, printf, stdversion, stringintconv and tests.

The full `go vet` runs more than thirty analyzers. Some that `go test` leaves out:

- **copylocks**: a value that contains a `sync.Mutex` passed or assigned by value, so each copy has its own lock;
- **lostcancel**: the cancel function from `context.WithCancel` or `WithTimeout` never called;
- **unusedresult**: the result of a call such as `fmt.Sprintf` thrown away;
- **structtag**: a malformed struct tag such as `json:name` without quotes.

`go tool vet help` lists them all, and `go tool vet help printf` explains one. Run the full `go vet ./...` before you commit, or in CI; linters such as golangci-lint include it.

`go run` runs no vet checks at all. That is why the starting code below runs, prints wrong output and then panics, while Check refuses to start the tests.

## The checks in this exercise

- **printf** compares each verb in a format string with the type of its argument. It knows the `fmt`, `log` and `testing` functions and also finds your own functions that pass a format string on to them.
- **stringintconv** reports `string(n)` where `n` is an integer type. The conversion is legal and returns the character with code `n`, so `string(65)` is `"A"`. To get digits use `strconv.Itoa`, or `string(rune(n))` if you did mean a character.
- **errorsas** reports a second argument to `errors.As` that is not a pointer to an error type or to an interface. `errors.As` stores what it finds through that pointer; given anything else, it panics.

## Your task

Press Check first and read what vet reports. Each line names a file, a line and a column. Then fix the three functions:

1. `Summary`: make the verbs match the arguments.
2. `Label`: produce decimal digits.
3. `FailedPath`: pass `errors.As` a pointer to `pathErr`.

The tests check the results too, so a fix that only silences vet is not enough.
