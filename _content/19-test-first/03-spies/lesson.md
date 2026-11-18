The task: count down from 3, one number per line with a one-second pause after each, then print `Go!`:

```
3
2
1
Go!
```

## Thin slices

Each cycle adds one small, working piece. With what the previous lesson showed, the first test passes a `bytes.Buffer` and wants `"3\n"`; `Countdown(out io.Writer)` writes one line and passes. The next test wants the whole text, and a loop makes it pass. Then the pauses: a `time.Sleep(time.Second)` after each number makes the program look right, and the tests still pass. But now they take three seconds, and nothing in them checks the pauses. Delete the `time.Sleep` call and they still pass.

## A spy

As with the writer, the fix is to make the dependency a parameter. `Countdown` does not need to know how long a pause is, or how it happens, so the interface has one method:

```go
type Sleeper interface {
	Sleep()
}
```

The program passes a sleeper that really sleeps. The test passes a *spy*: a test double that does nothing except record how it was used. The first spy counted its calls:

```go
type SpySleeper struct {
	Calls int
}

func (s *SpySleeper) Sleep() { s.Calls++ }
```

The test wanted 3 calls; it failed until `Countdown` called `sleeper.Sleep()` instead of `time.Sleep`, and then it ran in no time.

## Break it on purpose

Is a count enough? A good way to find out is to break the code and see whether a test notices. Move the three sleeps before the loop that writes: the program now waits three seconds and then prints everything at once, and the count test still passes. The requirement is about *order*: write, sleep, write, sleep, write, sleep, write.

To see the order, one spy has to record both kinds of calls in one list. It implements both interfaces, and the test passes the same spy as the writer and as the sleeper:

```go
spy := &spyCountdownOperations{}
Countdown(spy, spy)
// spy.Calls should be write, sleep, write, sleep, write, sleep, write
```

`fmt.Fprintln` builds the whole line and then calls `Write` once, so each line is one `write` in the list.

Spy on what the requirement talks about, and no more. A test that records every internal call breaks on each refactor, even when the behaviour stays the same. If a spy grows hard to set up, the code under test probably has too many dependencies.

## Configuring the pause

The sleeper in `main` should be configurable, and that needs a test too. `ConfigurableSleeper` holds a duration and a `sleep func(time.Duration)`, which is `time.Sleep` in the program. `TestConfigurableSleeper` in `main_test.go` passes a spy method as that function and checks that it got 5 seconds, without waiting for them. A function value is often the simplest thing to inject when the dependency is a single function.

## Your task

`Countdown` is correct. Write the test that would have caught the bugs above:

1. In `main.go`, finish the spy: `Sleep` appends `sleep` to `Calls`, `Write` appends `write`.
2. Write `testCountdown`. As in the Testing chapter, the test body lives in `main.go` and gets the function under test as a parameter. Check two things:
   - what `countdown` writes: pass a `bytes.Buffer` as the writer and any spy as the sleeper, and compare the text with `"3\n2\n1\nGo!\n"`;
   - the order of the calls: pass one spy as both, and compare `spy.Calls` with the full list you want. `slices.Equal` compares two slices.

`TestCountdown` runs your test with `Countdown`, so it must pass. `checker_test.go` runs it with five broken versions, and it must fail for each, with a message. Run the program to see the real countdown.

*Adapted from the "Mocking" chapter of Learn Go with Tests (MIT licence).*
