This lesson covers how a test reports a failure, whether it stops or goes on, and how to move repeated setup into helper functions.

## t.Error or t.Fatal

`t` has two families of methods for reporting a failure:

- `t.Error` and `t.Errorf` mark the test as failed and let it go on.
- `t.Fatal` and `t.Fatalf` mark it as failed and stop it at once. They call `runtime.Goexit`, so deferred calls still run. Call them only from the goroutine that runs the test.

Prefer `t.Error`. A test that goes on reports every wrong value in one run, so you fix all of them at once instead of one per run. Use `t.Fatal` when going on makes no sense: the setup failed, or the function returned an error and there is no result to check.

```go
got, err := ParseEntry(line)
if err != nil {
	t.Fatalf("ParseEntry(%q) returned error: %v", line, err) // nothing to check
}
if got.Level != "WARN" {
	t.Errorf("ParseEntry(%q).Level = %q, want %q", line, got.Level, "WARN")
}
if got.Msg != "disk almost full" {
	t.Errorf(...) // reported even when Level was wrong too
}
```

A struct whose fields can be compared with `==` can also be checked in one go: `if got != want`, with `%+v` in the message to show the field names.

## Test helpers

Code that several tests repeat, such as reading an input file, goes into a helper function. A helper receives `t` and calls `t.Helper()` first:

```go
func readTestdata(t testing.TB, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
```

Without `t.Helper()`, a failure is reported at the `t.Fatal` line inside the helper, which is the same for every caller. With it, the report points at the line in the test that called the helper.

Take `testing.TB`, the interface that `*testing.T`, `*testing.B` and `*testing.F` implement, when the helper does not need anything specific to tests, so benchmarks and fuzz tests can use it too.

Use helpers for setup and for preparing input. Don't build a set of `assertEqual`-style helpers: the Go test comments advise against assertion libraries, because they stop tests early or hide what was checked. An `if` with a precise message says more.

`go test` runs the test binary in the package's source directory, and the go tool ignores directories named `testdata`. That makes `testdata/` the usual place for input files.

## Your task

`ParseEntry` in `main.go` is correct. Write two functions:

1. `readTestdata(t, name)`: a helper that returns the contents of `testdata/name`. When the file cannot be read, it stops the test with a message that includes the error. Call `t.Helper()` before you report anything.
2. `testParseEntry(t, parse)`: the body of a test for `parse`, as in [Writing a test](#/testing/first-test). Read `warn.log` with your helper, parse it and check that you get level `WARN` and message `disk almost full`.

`checker_test.go` runs `readTestdata` with an existing and a missing file, `testParseEntry` in a directory without `warn.log`, and `testParseEntry` with three broken parsers. One of them gets both fields wrong: your messages must show both wrong values.
