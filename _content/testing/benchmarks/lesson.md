A benchmark measures how long code takes and, if you ask, how much it allocates. It is a function `BenchmarkXxx(b *testing.B)` in a `_test.go` file. Since Go 1.24 the body is a loop over `b.Loop()`:

```go
func BenchmarkJoinPlus(b *testing.B) {
	parts := strings.Fields(strings.Repeat("lap ", 100)) // setup, not measured

	for b.Loop() {
		joinPlus(parts)
	}
}
```

`b.Loop` keeps returning true until the measurement is precise enough. The timer starts at its first call and stops when it returns false, so setup before the loop and cleanup after it are not measured. Inside the loop, the compiler keeps the arguments and results of calls alive, so it cannot remove the call you are measuring because its result is unused.

Older benchmarks loop `for i := 0; i < b.N; i++` instead. The testing package then calls the whole function several times with a growing `b.N`, setup included, and the benchmark has to call `b.ResetTimer` after expensive setup itself. Use `b.Loop` in new code, and don't mix the two in one benchmark.

## Running benchmarks

`go test` runs benchmarks only when `-bench` selects them:

```sh
go test -run '^$' -bench=. -benchmem
```

`-run '^$'` matches no test, so only the benchmarks run. `-benchmem` adds allocation counts. The output has one line per benchmark:

```
BenchmarkJoinPlus-16       	   94618	     13271 ns/op	   41745 B/op	     198 allocs/op
BenchmarkJoinBuilder-16    	 2096167	       534.1 ns/op	    1016 B/op	       7 allocs/op
```

The name ends with `GOMAXPROCS`. Then come the number of iterations, the time per iteration, and the bytes and allocations per iteration. Numbers from one run are noisy: run with `-count=10` before and after a change and compare the two outputs with `benchstat`, which tells you whether a difference is real.

The course cannot pass `-bench` to `go test`, so this example uses `testing.Benchmark`, which runs a benchmark function from ordinary code and returns a `BenchmarkResult`. `main_test.go` has the same benchmarks in the usual form, for your own terminal.

Run the example. `+=` copies the whole string on every step, so its time and allocations grow with the number of parts; `strings.Builder` grows one buffer.

## Other flags worth knowing

- `-race` builds the tests with the race detector. It reports two goroutines that access the same memory without synchronization while at least one of them writes. It finds only races that happen during the run, so it needs tests that exercise the concurrent code. On Linux and Windows it needs cgo and a C compiler (on macOS it does not); it makes code slower and uses more memory, and is still worth running on every change of concurrent code: `go test -race ./...`.
- `-cover` prints the percentage of statements the tests run. `-coverprofile=c.out` writes the details, and `go tool cover -html=c.out` shows them per line.
- `-short` makes `testing.Short()` return true. Slow tests check it and call `t.Skip`, so `go test -short` gives a quick run.
- `-timeout` stops a test binary that runs too long; the default is 10 minutes. `-failfast` stops starting new tests after the first failure. `-shuffle=on` runs tests in random order, which finds tests that depend on each other.
- `-v`, `-run` and `-count` were in [Writing a test](#/testing/first-test).

`go help testflag` lists them all.
