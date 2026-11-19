`yield` returns `false` when the loop body has left the loop. From that point the loop is finished: there is no body to run. If the iterator calls `yield` again, the runtime panics with

```
panic: runtime error: range function continued iteration after function for loop body returned false
```

So every call to `yield` in an iterator needs its result checked:

```go
for i := 0; i < limit; i += 2 {
	if !yield(i) {
		return
	}
}
```

After `false` the iterator may still clean up (close a file, release a lock), but it must not call `yield` again and should return soon.

`Evens` in the example ignores the result. The bug stays hidden as long as every loop takes all the values, because then `yield` never returns `false`. The first loop runs fine. The second loop breaks on 2, `Evens` calls `yield(4)`, and the program crashes. The stack trace names two places: the loop in `main` and the `yield` call inside `Evens.func1`, the function literal that the bad call is in.

`go vet` does not report this bug; the example passes it. Test early exit yourself: in a test, call the iterator by hand with a `yield` that returns `false` and count how many times it is called. The exercises in this chapter test it that way.

Run the example to see the panic. Then add the check to `Evens` and run it again: the second loop prints 0 and 2, and the program prints "done".
