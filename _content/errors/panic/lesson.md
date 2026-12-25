`panic` stops the normal flow of a function. Deferred calls run, the function returns to its caller, and the panic continues up the call stack. If nothing stops it, the program exits and prints a stack trace. The runtime panics by itself when code does something impossible, such as indexing past the end of a slice or writing to a nil map.

Return an error when a failure can happen in a correct program: bad input, a missing file, a network timeout, a full disk. The caller decides what to do.

Panic when the program itself is wrong and going on would only spread the damage:

- a value that the programmer wrote and that has to be valid, such as a regular expression in the source or a file embedded into the binary;
- a state that the code was written to make impossible.

Many packages offer both forms. `regexp.Compile` returns an error and suits a pattern that comes from a user. `regexp.MustCompile` panics and suits a pattern written in the source, usually in a package-level `var`: a typo then stops the program as soon as it starts, not at some later moment. If you write such a function yourself, name it `MustX` and use it only for values the programmer controls.

`recover` stops a panic and returns the value that was passed to `panic`. It only has an effect when it is called directly by a deferred function, and it returns `nil` when there is no panic. Use it at a boundary where one failure should not end the whole program: `net/http` recovers a panic in a request handler and goes on serving other requests. Don't use `panic` and `recover` as a substitute for returning errors, and don't let a panic escape your package for something an error could report.

`recover` stops only a panic of its own goroutine. A panic in a [goroutine](#/concurrency/goroutines) runs the deferred calls of that goroutine and no others, so the function that started it cannot recover it:

```go
func main() {
	defer func() { fmt.Println("recovered:", recover()) }() // does not run

	go func() {
		var counts map[string]int
		counts["go"]++
	}()

	select {} // wait
}
```

The program ends with `panic: assignment to entry in nil map` and exit status 2, whatever the other goroutines are doing. The same happens in a server: `net/http` recovers a panic in the handler, but not in a goroutine that the handler started. A goroutine that runs code that may panic needs a deferred `recover` of its own, as `safely` below has.

The example shows both sides: `MustCompile` for a fixed pattern, `Compile` for a pattern from outside, and a `safely` function that turns a panic in one job into an error and lets the next job run.
