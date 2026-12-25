A test can only check what it can see. A function that prints with `fmt.Printf` sends its text to the process's standard output, and the test has no simple way to read it:

```go
func Greet(name string) {
	fmt.Printf("Hello, %s\n", name)
}
```

Writing the test first exposes this at once. Write the test you would like to have, and let it decide the shape of the code.

## Red: say where the text should go

The test wants to hand `Greet` something to write into and read it back afterwards. A `bytes.Buffer` does that:

```go
func TestGreet(t *testing.T) {
	var buf bytes.Buffer

	Greet(&buf, "Chris")

	if got, want := buf.String(), "Hello, Chris\n"; got != want {
		t.Errorf("Greet(&buf, %q) wrote %q to buf, want %q", "Chris", got, want)
	}
}
```

It does not compile, because `Greet` has no such parameter. The quickest way to compile is the type the test passes: `func Greet(w *bytes.Buffer, name string)`, body unchanged. Now the test runs and fails:

```
=== RUN   TestGreet
Hello, Chris
    main_test.go:14: Greet(&buf, "Chris") wrote "" to buf, want "Hello, Chris\n"
--- FAIL: TestGreet (0.00s)
```

The greeting is there, but above the failure message, in the test's output: it went to standard output, not into `buf`. The failure says exactly what is wrong.

## Green, then refactor

`fmt.Fprintf` is `Printf` with a first argument that says where to write. `fmt.Printf` itself is `Fprintf` with `os.Stdout` as that argument. Writing to `w` makes the test pass.

The refactor comes from the other caller. `main` wants the greeting on the terminal, and `*bytes.Buffer` does not allow that:

```
cannot use os.Stdout (variable of type *os.File) as *bytes.Buffer value in argument to Greet
```

`Greet` does not need a buffer. It needs something with a `Write` method, and that is `io.Writer`:

```go
type Writer interface {
	Write(p []byte) (n int, err error)
}
```

`*bytes.Buffer`, `*os.File`, `*strings.Builder`, network connections and `http.ResponseWriter` all implement it. With `w io.Writer`, the test passes a buffer, `main` passes `os.Stdout`, and both compile.

Passing in what a function depends on, instead of letting the function reach for it, is called *dependency injection*. It needs no framework: it is a parameter of an interface type. The test asked for it because it needed to see the output, and the same change made `Greet` usable in more places.

## Your task

The starting code is at the red step. `Greet` already takes an `io.Writer`, but still prints to standard output, and `GreetHandler` is empty.

1. Make `TestGreet` pass: write the greeting to `w`.
2. Make `TestGreetHandler` pass. `http.ResponseWriter` is an `io.Writer` too, so the handler can pass its `w` straight to `Greet`. The name comes from the query string: `r.URL.Query().Get("name")`.

An HTTP server calls a *handler* such as `GreetHandler` for each request: `r` is the request, and what the handler writes to `w` is sent to the client. [Handlers](#/http/handlers) and [Testing handlers with httptest](#/http/httptest) explain both in detail.

The handler test calls `GreetHandler` directly, with an `httptest.ResponseRecorder` in place of the network. The recorder is an `http.ResponseWriter` that keeps the status and the body for the test to check. A handler that never calls `WriteHeader` answers 200, and the recorder reports that too.

*Adapted from the "Dependency Injection" chapter of Learn Go with Tests (MIT licence).*
