Go has testing built in: the `testing` package and the `go test` command. A test is a function in a file whose name ends in `_test.go`. `go build` and `go run` skip these files; `go test` compiles them together with the package and runs every function of this form:

```go
func TestXxx(t *testing.T)
```

The part after `Test` must not start with a lowercase letter. `go test` runs some `go vet` checks before the tests, and one of them stops the run with "Testreverse has malformed name".

A test calls the code, compares the result with the value it expects, and reports a mismatch through `t`:

```go
func TestReverse(t *testing.T) {
	got := Reverse("abcd")
	want := "dcba"
	if got != want {
		t.Errorf("Reverse(%q) = %q, want %q", "abcd", got, want)
	}
}
```

There is no assertion library: an `if` and `t.Errorf` do the job. `t.Errorf` marks the test as failed, records the message and lets the test go on. A test that returns without reporting a failure passes. A panic fails it too.

## Failure messages

Someone reading the message should understand the failure without opening the test. The Go wiki's test comments suggest a fixed shape: the function, its input, what it returned, then what you wanted:

```
Reverse("abcd") = "dbca", want "dcba"
```

Use `%q` for strings, so that an empty string or a trailing space shows up. Print *got* before *want* and say which is which.

## Running tests

```sh
go test               # the package in the current directory
go test ./...         # every package in the module
go test -v            # also print each test's name and t.Log output
go test -run Reverse  # only tests whose names match a regular expression
go test -count=1      # run the tests even when a cached result exists
```

When you name packages, as in `go test .` or `go test ./...`, `go test` caches successful results and prints `(cached)` when nothing has changed. `-count=1` is the usual way to make it run the tests again.

In this course, Check runs `go test -json -count=1 .` and lists each test with its result.

## Your task

You would usually write `TestReverse` in `main_test.go`. In this course test files are read-only, so the body of the test lives in `main.go`:

```go
func testReverse(t testing.TB, reverse func(string) string)
```

`testing.TB` is an interface with the methods that `*testing.T` has, such as `Errorf` and `Fatal`, so you write the body as you would in a test. The function under test comes in as `reverse`.

- `TestReverse` in `main_test.go` calls `testReverse(t, Reverse)`. `Reverse` is correct, so your checks must pass.
- `checker_test.go` calls `testReverse` with four broken versions of `Reverse` and a recorder in place of `t`. Your test must report a failure for each of them. A test that cannot fail does not test anything.

Write checks in `testReverse` that pass for `Reverse` and fail for the broken versions. Each message has to contain the input, the result and the value you want, as in the example above: the checker looks for these three values. Press Check; a failing case says which broken version your test missed, or shows a message that leaves something out.
