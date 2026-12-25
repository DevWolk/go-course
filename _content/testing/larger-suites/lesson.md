This lesson is about what a package needs when its tests grow: expected results that are too long for the test code, setup for the whole package, and tests that are too slow or need too much to run every time.

## Golden files

A *golden file* holds the expected output of a test. The test compares its result with the file instead of a string in the code. This suits long output, such as a report, a web page or generated code. For a short value, a string next to the call is easier to read.

A flag writes the files, so nobody edits them by hand. A test file declares it like any program declares a flag ([Command-line arguments, flags and subcommands](#/building/command-line)). `flag.Bool` returns a pointer, so the test reads the value with `*update`:

```go
var update = flag.Bool("update", false, "write the golden files instead of comparing with them")

func TestReport(t *testing.T) {
	golden(t, "report", Report(runs), *update)
}
```

`go test` passes flags that it does not know to the test binary:

```sh
go test            # compares
go test -update    # writes testdata/report.golden
```

- `-update` accepts whatever the code returns, right or wrong. Read the difference in version control before you commit the file.
- Without `-update`, a missing file must fail the test. If the helper created it, a test whose file was never committed would always pass.
- The output has to be the same in every run and on every machine. Take out the current time, map order, absolute paths and the local time zone.
- Only the test binaries that declare the flag know it. `go test ./... -update` fails in the other packages with `flag provided but not defined: -update`, so name the package.
- If Git converts line endings on Windows, the files change there. The line `*.golden -text` in `.gitattributes` turns that off.

## TestMain

If a package has a function `TestMain(m *testing.M)` in a test file, `go test` calls it instead of the tests, and `m.Run()` runs them:

```go
func TestMain(m *testing.M) {
	time.Local = time.UTC

	m.Run()
}
```

`Report` shows local times. This `TestMain` sets the time zone for all tests of the package, so the golden file fits everywhere.

There is one `TestMain` per package. Use it for what the whole test binary needs once: a setting of the process, or an expensive resource such as a database server that all tests share. For everything else use a helper with `t.Cleanup` ([Temporary files, environment and cleanup](#/testing/setup-and-cleanup)): each test then says what it needs and gets its own copy, and running a single test does not start the rest.

When `TestMain` returns, the test binary exits with the status that `m.Run` returned, so a `defer` in `TestMain` works. Code written before Go 1.15 calls `os.Exit(m.Run())`, and `os.Exit` runs no deferred calls. The flags are not parsed yet when `TestMain` starts: call `flag.Parse()` first if it reads one, or calls `testing.Short()`.

## Slow tests

A slow test asks for `testing.Short()` and skips itself. It runs by default, and `go test -short` leaves it out:

```go
if testing.Short() {
	t.Skip("slow: formats 100,000 runs")
}
```

`go test -v` lists the skipped tests with their reason.

## Tests that need something outside

An *integration test* uses something that is not part of the package: a database, a server, another program. It should not fail for somebody who does not have it, so it runs only on request.

One way is a build constraint at the top of the test file. `go test` compiles `integration_test.go` in this lesson only with `go test -tags integration`:

```go
//go:build integration

package main
```

The other way is a check at the start of the test, usually for an environment variable that the test needs anyway:

```go
dsn := os.Getenv("TEST_DATABASE_URL")
if dsn == "" {
	t.Skip("TEST_DATABASE_URL is not set")
}
```

Without the tag, the compiler and `go vet` do not see the file at all: it can stop compiling and nobody notices. Run `go vet -tags integration ./...` in CI even where the tests themselves do not run. The second way avoids this, because the file is always compiled. [Build constraints and per-OS files](#/building/build-constraints) explains the constraints.

## Your task

Write the helper `golden(t, name, got, update)` in `main.go`:

1. With `update`, write `got` to `testdata/name.golden`. Create `testdata` with `os.MkdirAll` if it is missing. The test passes.
2. Without `update`, read the file. When it cannot be read, stop the test with a message that contains the error. When its text differs from `got`, report both texts and mention the flag `-update`.

`checker_test.go` calls `golden` in temporary directories. In a terminal, open the lesson's directory and try the flags on `main_test.go` as well: change a column in `Report`, look at the failure of `go test`, run `go test -update`, and try `-short -v` and `-tags integration`.
