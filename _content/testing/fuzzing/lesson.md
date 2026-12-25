A table test checks the inputs you thought of. A fuzz test also tries inputs you did not think of: the fuzzing engine generates them by changing known inputs at random, and keeps the changes that reach new code.

A fuzz test is a function `FuzzXxx(f *testing.F)`. It registers some starting inputs, the *seed corpus*, with `f.Add`, and passes the *fuzz target* to `f.Fuzz`:

```go
func FuzzJoinSplit(f *testing.F) {
	f.Add("Berlin", "Paris")
	f.Add("Paris, France", "")

	f.Fuzz(func(t *testing.T, a, b string) {
		line := Join([]string{a, b})
		got, err := Split(line)
		// check got and err
	})
}
```

The target takes `*testing.T` and one or more arguments of these types: `string`, `[]byte`, the integer types, `float32`, `float64` and `bool`. Each `f.Add` call passes values of exactly those types, in the same order.

Since the inputs are random, the target cannot have a table of wanted results. It checks properties that hold for every input instead:

- a round trip gives back what went in: `Split(Join(fields))` returns `fields`, decoding an encoded value returns the value;
- the result has a known shape: valid UTF-8, no longer than a limit, sorted;
- the code does not panic.

## Running fuzz tests

A plain `go test` does not fuzz. It runs the target once for each seed input, as subtests named `FuzzJoinSplit/seed#0`, `seed#1` and so on, so the seeds work as ordinary test cases. This is how Check runs them in this course.

To fuzz, name one fuzz test in one package:

```sh
go test -fuzz=FuzzJoinSplit -fuzztime=30s
```

Without `-fuzztime` it runs until it finds a failure or you stop it. Inputs that reach new code are kept in the build cache for the next run. When the target fails, `go test` writes the failing input to `testdata/fuzz/FuzzJoinSplit/` in the package and prints how to run that case again. Commit that file: from then on, plain `go test` runs it with the seeds, as a regression test.

The engine needs coverage instrumentation to find new paths, which `go test` supports on amd64, arm64 and loong64. It runs `GOMAXPROCS` workers at once unless `-parallel` says otherwise, so it keeps the machine busy. Run it on your machine or in a scheduled job, not in every quick test run.

## Your task

`Join` joins fields with commas and puts a backslash in front of a comma inside a field. `Split` takes the line apart again. Run the program: the field `C:\temp` comes back as `C:temp`.

The fuzzer found this bug. Running `go test -fuzz=FuzzJoinSplit` on this code printed:

```
--- FAIL: FuzzJoinSplit (0.06s)
    --- FAIL: FuzzJoinSplit (0.00s)
        main_test.go:21: Split("0,\\") returned error split "0,\\": backslash at the end of the line; Join(["0" "\\"]) built that line

    Failing input written to testdata/fuzz/FuzzJoinSplit/4e82daebb282b78f
    To re-run:
    go test -run=FuzzJoinSplit/4e82daebb282b78f
```

That file is in this lesson's `testdata/fuzz/FuzzJoinSplit/`, so Check runs it next to the three seeds, and it fails. Fix `Join`: a backslash inside a field has to be escaped too, or `Split` reads it as the start of an escape.

The failing input is one case of the bug, not the whole bug. If `Split` accepted a backslash at the end of the line, this input would pass and `C:\temp` would still come back as `C:temp`. `TestJoinSplitBackslash` checks fields with a backslash in other places. When you fix a bug that the fuzzer found, run the fuzzer again afterwards.
