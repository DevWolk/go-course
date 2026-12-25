Guessing which part of a program is slow usually ends in a faster piece of code that did not matter. A *profile* measures it. While the program runs, the runtime notes at regular intervals which function is running and who called it, and the tool `pprof` adds this up.

A benchmark ([Benchmarks and other test flags](#/testing/benchmarks)) tells you how long a piece of code takes. A profile tells you where the time goes. Usually you need both: the profile to find the place, the benchmark to check the change.

## Write a profile

A program writes its own profile with `runtime/pprof`:

```go
f, err := os.Create("cpu.out")
// ...
if err := pprof.StartCPUProfile(f); err != nil {
	return err
}
defer pprof.StopCPUProfile()
```

Stop the profile before the program ends, or the file stays incomplete. `os.Exit` and `log.Fatal` skip deferred calls, so the example does the work in `run` and calls `log.Fatal` only in `main`. Measure at least a second of work: the CPU profile takes 100 samples per second for each busy processor.

A memory profile needs no start. The runtime always notes a sample of all allocations, about one per 512 KiB, and `pprof.Lookup("allocs").WriteTo(f, 0)` writes what it has.

In a benchmark, `go test` does this for you:

```sh
go test -bench Totals -cpuprofile cpu.out -memprofile mem.out
```

## Read it

The example adds up 300,000 lines of text. Its flags name the files for the profiles. Run it in a terminal in the lesson's directory ([Go local](#/welcome/go-local)):

```sh
go run . -cpuprofile cpu.out -memprofile mem.out
go tool pprof -top -nodecount=5 cpu.out
```

`-top` lists the functions in which the processor spent the most time (the first lines are left out here):

```
Duration: 1.63s, Total samples = 2420ms (148.75%)
      flat  flat%   sum%        cum   cum%
     420ms 17.36% 17.36%      460ms 19.01%  runtime.tryDeferToSpanScan
     120ms  4.96% 22.31%      150ms  6.20%  runtime.mallocgcTinySC2
     110ms  4.55% 26.86%      170ms  7.02%  regexp.onePassCopy
     110ms  4.55% 31.40%      110ms  4.55%  runtime.(*mspan).moveInlineMarks
      80ms  3.31% 34.71%      180ms  7.44%  regexp.(*Regexp).tryBacktrack
```

- **flat** is the time in the function itself.
- **cum**, for cumulative, also counts the functions it called.
- The samples add up to more than the duration because several processors were busy: the garbage collector works beside the program.

None of these functions is ours. That is normal: programs spend their time deep in libraries and in the runtime. Sort by `cum` to see which of our functions leads there:

```
$ go tool pprof -top -cum -nodecount=7 cpu.out
      flat  flat%   sum%        cum   cum%
         0     0%     0%      1.64s 67.77%  main.main
         0     0%     0%      1.64s 67.77%  main.run
         0     0%     0%      1.64s 67.77%  runtime.main
         0     0%     0%      1.51s 62.40%  main.totals
         0     0%     0%      1.48s 61.16%  main.parse
         0     0%     0%      1.29s 53.31%  regexp.Compile (inline)
         0     0%     0%      1.29s 53.31%  regexp.MustCompile
```

`-list` shows the time per line of one function. Two of its lines count:

```
$ go tool pprof -list main.parse cpu.out
         .      1.29s     19:	re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} (.+) (\d+) m$`)
         .      190ms     21:	m := re.FindStringSubmatch(line)
```

The program compiles the same regular expression for each line. The memory profile, read with the same commands, points to the same place: 2.72 of 2.77 GB were allocated there. That also explains `runtime.tryDeferToSpanScan`, which is part of the garbage collector.

Move the `MustCompile` to a package variable and measure again. Here the time went from 1.63 s to 0.16 s, and the allocated memory from 2.77 GB to 38 MB. The function `report` does not appear in either profile. Making it faster would be wasted work.

For memory, choose what to count with `-sample_index`: `alloc_space` and `alloc_objects` count everything that was allocated, `inuse_space` and `inuse_objects` what was still in use. Look at the first two to make a program faster, and at the last two if it uses too much memory.

`go tool pprof -http=: cpu.out` shows the same data in the browser, as a graph and as a flame graph. It starts a small web server, so it needs Go on your own machine: your browser cannot reach a server inside the course's container. The same holds for `go tool trace` below.

## A running server

A server does not end, so it serves its profiles over HTTP. Importing `net/http/pprof` registers handlers below `/debug/pprof/` on `http.DefaultServeMux`:

```go
import _ "net/http/pprof"

go func() {
	log.Println(http.ListenAndServe("127.0.0.1:6060", nil))
}()
```

The tool reads from the address directly:

```sh
go tool pprof -top 'http://127.0.0.1:6060/debug/pprof/profile?seconds=5'
go tool pprof -top http://127.0.0.1:6060/debug/pprof/heap
```

Keep this on a private address, as above. The pages show the program's internals and its command line, and anybody who can open them can make the server do extra work. If the public server uses `http.DefaultServeMux`, which `ListenAndServe` does when its handler is `nil`, the import adds the pages to the public server. Give the public server a mux of its own ([Routing with ServeMux](#/http/routing)).

## When time passes without work

A CPU profile shows only work. If a program is slow while the processor is idle, because goroutines wait for a lock, a channel or the network, use an *execution trace*. It records when each goroutine ran, what it waited for and when the garbage collector was active. `go test -trace trace.out`, `runtime/trace.Start` or `/debug/pprof/trace?seconds=5` writes one, and `go tool trace trace.out` opens it in the browser. A trace grows quickly, so record a few seconds. Since Go 1.25, `trace.FlightRecorder` keeps only the last few seconds in memory, and the program writes them out when something unusual has happened.
