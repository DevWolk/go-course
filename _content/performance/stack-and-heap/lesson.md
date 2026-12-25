A value lives in one of two places. The *stack* belongs to a function call: its values disappear when the function returns, which costs almost nothing. The *heap* holds values that live longer. Putting one there is an *allocation*. It takes time, and the garbage collector has to find out later that nobody uses the value any more ([The garbage collector](#/performance/garbage-collector)).

You don't choose the place. `new`, `&T{}` and `make` do not mean "heap", and a plain variable does not mean "stack". The compiler decides, and the program behaves the same either way. So this matters only for speed and memory use.

## Escape analysis

The compiler keeps a value on the stack if it can prove that nothing uses it after the function has returned. If it cannot, the value *escapes* to the heap. The usual reasons:

- **A pointer to it outlives the call.** It is returned, stored in a package variable or in something on the heap, or sent on a channel.
- **A function value captures it.** A closure that is returned or stored takes the variables it changes to the heap.
- **It goes through an interface.** Storing an `int` or a struct in an `any` needs a copy that the interface points to. And in `w.Write(buf)`, where `w` is an `io.Writer`, the compiler does not know which `Write` runs and must assume that it keeps `buf`.
- **Its size is large or not known in advance.** `make([]int, n)` allocates, except when the slice turns out to be tiny: up to 32 bytes in Go 1.27.

Passing a pointer *down* to a function the compiler can see is no reason to escape: the caller's value is still there while the called function runs.

A returned pointer does not always allocate either. If the compiler puts the body of a small function into its caller, called *inlining*, it sees what the caller does with the pointer.

## Ask the compiler

`-gcflags=-m` prints the decisions. Open a terminal in the lesson's directory ([Go local](#/welcome/go-local)) and run

```sh
go build -gcflags=-m .
```

It also builds the program, as a file called `lesson`. These are some of the lines for the example:

```
./main.go:14:6: can inline newPoint
./main.go:47:15: &Point{...} does not escape
./main.go:52:22: &Point{...} escapes to heap
./main.go:56:14: make([]int, 100) does not escape
./main.go:61:14: make([]int, 10000) escapes to heap
./main.go:66:14: make([]int, size) does not escape
./main.go:71:14: size escapes to heap
./main.go:79:2: moved to heap: calls
```

Lines 47 and 52 both call `newPoint`. The first forgets the pointer, the second keeps it. `-gcflags=-m=2` adds the reason for each decision, for example `too large for stack` for line 61.

The answer depends on the version of Go. Recent releases keep more values on the stack than older ones, so look again before you repeat an old rule.

## Count the allocations

The compiler's list is not the whole story. It says that the slice of `size` ints in line 66 does not escape, which is true, but the compiler does not know its size, so the running program still allocates it. Measure:

```go
allocs := testing.AllocsPerRun(100, func() {
	keptPoint = newPoint(1, 2)
})
```

`AllocsPerRun` calls the function once to warm up, then the given number of times, and returns the average number of allocations. Unlike a measured time, the number is the same on a fast and on a slow machine, so a test can check it. It counts the allocations of the whole program: don't use it while other goroutines work. In a test that called `t.Parallel` it panics.

The example calls it from `main`. Run it and compare each line with the function. Everything it wants to keep goes into package variables, because the compiler would keep a value that nobody reads on the stack or remove it. The closure costs two allocations: the variable `calls` and the function value.

## What to do with this

Write the clear version first. Return a struct instead of a pointer to it if nobody has to change the original: copying a few words is cheaper than an allocation. Look further only when a profile shows that a function allocates too much ([Profiling](#/performance/profiling)); [Fewer allocations](#/performance/fewer-allocations) shows the usual ways to fix it.
