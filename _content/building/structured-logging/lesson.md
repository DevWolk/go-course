A line from the `log` package is text. To find every failed payment over 100 euros, a program would have to pick the numbers out of sentences. `log/slog` writes *records* instead: a time, a level, a message, and attributes, which are pairs of a key and a value.

```go
logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
logger.Info("payment done", "id", 7, "amount", 1250)
```

```
{"time":"2026-12-25T12:12:37.511839361Z","level":"INFO","msg":"payment done","id":7,"amount":1250}
```

The `Logger` has the methods you call. The *handler* behind it decides what happens with each record. `slog.NewTextHandler` writes the same record as `key=value` pairs, `... level=INFO msg="payment done" id=7 amount=1250`.

Keep the message the same for every record of a kind, and put what varies into attributes. `logger.Info(fmt.Sprintf("payment %d done", id))` gives up what the package is for.

## Attributes

Keys and values alternate after the message. If one is missing, the record says so with the key `!BADKEY`, and `go vet` reports the call: `call to slog.Logger.Warn missing a final value`. Typed attributes cannot go wrong that way, and you can mix the two forms:

```go
logger.Info("payment done", slog.Int("id", 7), slog.String("currency", "EUR"))
```

Log an error as an attribute too: `logger.Error("payment failed", "err", err)`.

`With` returns a logger that adds the same attributes to every record:

```go
reqLog := logger.With("request", requestID)
```

`slog.Group` puts attributes under one key, and `WithGroup` puts everything that follows on that logger under one:

```go
logger.Info("query", slog.Group("db", "table", "users"), "rows", 3)
// ..."msg":"query","db":{"table":"users"},"rows":3}

logger.WithGroup("db").Info("query", "table", "users", "rows", 3)
// ..."msg":"query","db":{"table":"users","rows":3}}
```

## Levels and options

The levels are `Debug`, `Info`, `Warn` and `Error`. A handler leaves out records below its minimum, which is `Info` unless you change it in `slog.HandlerOptions`, the second argument of both handlers:

- `Level` is the minimum. Give it a `*slog.LevelVar` to change the level while the program runs, for example with `level.Set(slog.LevelDebug)`.
- `AddSource: true` adds the file and line of the call.
- `ReplaceAttr` is a function that sees every attribute before it is written and returns the one to write. It can rename a key, hide a secret, or drop an attribute by returning `slog.Attr{}`. It is called for the time, the level and the message as well, and for the attributes inside a group, but not for the fields of a struct that is logged as one value.

The arguments of a call are computed even when its record is left out. Do not call an expensive function in the arguments of `Debug`.

A type can also decide by itself how it is logged, by implementing `slog.LogValuer`. A `Token` type whose `LogValue` returns `slog.StringValue("REDACTED")` is logged as `REDACTED` when the token is the value of an attribute. Inside a struct, a slice or a map it is printed as it is, so do not log a value that holds a secret somewhere inside.

## The default logger

`slog.Info` and the other functions of the package use the default logger, which writes through the `log` package: `2026/12/25 12:12:37 INFO default a=1`. `slog.SetDefault(logger)` replaces it, usually at the start of `main`. After that, `log.Println` from older code goes to your handler too, as a record at level `Info`.

Functions that take a `*slog.Logger` as a parameter are easier to test than functions that use the default one.

## Logs in tests

Pass a logger that writes to a `bytes.Buffer`, then read the buffer:

- With a JSON handler, decode each line and compare the fields. The time differs in every run, so remove it first, or drop it with `ReplaceAttr`.
- When a test does not care about the log, pass `slog.New(slog.DiscardHandler)`.

## Your task

1. `newLogger`: return a logger with a JSON handler that writes to `w`, uses `level` as its minimum, and replaces the value of every attribute named `card` by `REDACTED`.
2. `payAll`: log the records that its comment lists, with the payment in a group. Go on with the next payment when one fails.

Run shows the records, first at level `Info`, then at `Debug`.
