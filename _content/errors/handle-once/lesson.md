Handle each error once. Handling means doing something about it: showing it to the user, logging it, retrying, using a fallback, or turning it into an exit code or an HTTP status. Returning the error, with or without added context, leaves the decision to the caller.

A common mistake is to log an error and return it as well:

```go
if err != nil {
	log.Printf("read config: %v", err)
	return err
}
```

`log.Printf` formats like `fmt.Printf` and writes the line to standard error, with the time in front; [Logging](#/building/logging) covers package `log`.

The caller cannot tell that the error was logged, so it logs it again, and so does its caller. One failure becomes several log lines, each with part of the story. The caller may even decide the error does not matter, because a retry worked, after the log has already recorded it as a failure.

At each place, pick one:

- you can deal with the error here: handle it and do not return it;
- you cannot: add context and return it.

The top of the call chain then logs one line with the whole story. In a command-line program that is usually `main`:

```go
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
```

Other places that handle errors: an HTTP handler logs the error and writes a status; a loop over independent items records the failure and goes on with the next item; a goroutine that has no caller to return to logs the error or sends it over a channel.

Keep `os.Exit` and `log.Fatal` in `main`. They end the program at once without running deferred calls, and a library that calls them takes the decision away from its caller.

Run the example. It shows the same failure twice: first logged at every layer, then wrapped and logged once.
