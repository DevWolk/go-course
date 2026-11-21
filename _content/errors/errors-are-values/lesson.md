[Errors](#/common-interfaces/errors) showed that `error` is an interface with one method, `Error() string`, and that `fmt` calls it when it prints an error. This chapter covers what Go code does with errors day to day: creating them, adding context, checking for a particular failure, and deciding where to deal with it.

A function that can fail returns an `error` as its last result. `nil` means it succeeded. When the error is not `nil`, don't use the other results unless the function's documentation says they are still valid (`io.Reader.Read` is one such case).

```go
port, err := parsePort(s)
if err != nil {
	return err
}
// port is valid here
```

Go has no exceptions. An error is an ordinary value: you can keep it in a variable, return it, put it in a slice or pass it to a function. The failure path is plain code that you can read and test like the rest of the program.

The compiler does not make you look at an error. If you ignore one, the program carries on with whatever the other results hold, usually zero values, as if nothing went wrong. Check every error you get.

Two functions create errors:

- `errors.New("port is empty")` returns an error with fixed text.
- `fmt.Errorf("port %d is out of range", n)` formats the text, like `fmt.Sprintf`.

Error messages usually end up inside longer messages, such as `load config: port 70000 is out of range 1-65535`. So:

- start with a lowercase letter and leave out the final period;
- say what went wrong and include the input that caused it;
- leave out words like "error" or "failed": whoever prints the message already knows it is an error.

The example rejects bad port numbers and keeps the errors in a slice to print at the end. `parsePort` drops the error that `strconv.Atoi` returned and writes its own message instead. The next lesson shows how to keep the original error.
