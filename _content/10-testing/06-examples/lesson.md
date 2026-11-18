An example function shows how to use your code, and `go test` checks that it still works. It lives in a `_test.go` file, takes no arguments, prints something, and ends with an `// Output:` comment:

```go
func ExampleFormatBytes() {
	fmt.Println(FormatBytes(1536))
	// Output: 1.5 KiB
}
```

`go test` runs the function, captures what it writes to standard output and compares it with the comment, ignoring leading and trailing space. When they differ, the example fails and prints both:

```
--- FAIL: ExampleFormatBytes (0.00s)
got:
1536 B
want:
1.5 KiB
```

An output of several lines goes on the lines after `// Output:`. When the order of the lines can change, for example because the code ranges over a map, use `// Unordered output:` instead. An example without an output comment is compiled but not run: a renamed function still breaks its build, but nothing checks what it prints.

## Names

The name says what the example is for, and pkg.go.dev shows the example in the documentation of that function, type or method:

```go
func Example()            // the package
func ExampleFormatBytes() // the function FormatBytes
func ExampleFeed()        // the type Feed
func ExampleFeed_Get()    // the method Feed.Get
```

To give one function several examples, add a suffix that starts with a lowercase letter: `ExampleFormatBytes_limits`. `go vet`, which `go test` runs, reports an example whose name refers to something that does not exist.

Examples suit code whose result is easy to print and read. They are documentation first: keep each one short and focused on how to call the code. Use ordinary tests for edge cases and error paths.

## Your task

`example_test.go` holds three examples. They describe how `FormatBytes` should work, but `FormatBytes` in `main.go` always prints the number of bytes. Press Check to see the examples fail, then write `FormatBytes` so that all three pass:

- below 1024, print the number and `B`: `1023 B`;
- from 1024 on, divide by 1024 until the value is below 1024 or the unit is GiB, and print one decimal place and the unit: `1.5 KiB`, `5.0 MiB`, `2048.0 GiB`.

`fmt.Sprintf("%.1f %s", value, unit)` prints one decimal place.
