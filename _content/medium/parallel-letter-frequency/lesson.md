Fan out: count each text in its own goroutine, then merge the partial counts into one map without a data race.

## Instructions

Count the frequency of letters in texts using parallel computation.

Parallelism is about doing things in parallel that can also be done sequentially.
A common example is counting the frequency of letters.
Employ parallelism to calculate the total frequency of each letter in a list of texts.

## Concurrency vs Parallelism

Go supports concurrency via [goroutines](#/concurrency/goroutines), which are started with the `go` keyword.
It is a simple, lightweight and elegant way to provide concurrency support and is one of the greatest strengths of the language.

You may notice that while this exercise is called _Parallel_ letter frequency you don't see the term "Parallel" used very often in Go.
Gophers prefer to use the term **Concurrent** to describe the management of multiple independent goroutines ("processes" or "threads" in other language contexts).
Although these terms are often used interchangeably Gophers like to be technically correct and use "concurrent" when discussing the seemingly simultaneous executions of goroutines.

While we can plan for our programs to run in parallel, and at times they may appear to run in parallel, without strict knowledge of the execution context of our code all we can guarantee is that processes will run concurrently.
In other words they may be executing sequentially faster than we can distinguish but not strictly simultaneously.

For more take a look at The Go Blog's post: [Concurrency is not parallelism](https://go.dev/blog/waza-talk).

Goroutines and channels start at [Goroutines](#/concurrency/goroutines); waiting for a group of goroutines is in [Waiting for goroutines: sync.WaitGroup](#/concurrency-patterns/waitgroup).

## In this course

Implement `Frequency` first: it counts the letters of one text, in lower case, and skips digits, white space and punctuation. Then make `ConcurrentFrequency` call it for each text in its own goroutine and merge the results.

The tests cannot tell a concurrent solution from a sequential one; both pass. Check runs them with the [race detector](#/concurrency-patterns/locks-and-atomics), so a data race, for example two goroutines writing to one map, fails the test.

To compare the speed, run `go test -bench .` in the lesson's directory ([Go local](#/welcome/go-local)). It runs `BenchmarkSequentialFrequency` and `BenchmarkConcurrentFrequency`. They are not a like-for-like pair: the sequential one counts all the texts joined into one string, the concurrent one counts the texts separately.

Adapted from the [Exercism Go track](https://github.com/exercism/go/tree/dafded5b8d89b1d289053efb9a7b2783a22a07b0/exercises/practice/parallel-letter-frequency), MIT licence.
