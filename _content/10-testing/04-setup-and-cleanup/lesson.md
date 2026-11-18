Many tests change something outside the code under test: they create files, set environment variables, start servers. Each test has to undo its changes, or the next test starts from a state it did not expect. `testing.T` has methods that do the undoing for you.

## t.Cleanup

`t.Cleanup(f)` registers `f` to run when the test and all its subtests have finished. Unlike `defer`, it works from inside a helper: the cleanup runs when the test ends, not when the helper returns. Cleanup functions run in last-in, first-out order, and they run even when the test fails or calls `t.Fatal`.

```go
srv := httptest.NewServer(handler)
t.Cleanup(srv.Close)
```

## t.TempDir

`t.TempDir()` creates a new directory and registers a cleanup that removes it with everything inside. Each call returns a different directory, so tests do not see each other's files. Write test files there, not into the package directory: the package may sit in the read-only module cache, and `go help testflag` asks tests not to write into the module.

## t.Setenv

`t.Setenv(key, value)` sets an environment variable and registers a cleanup that restores the old value. The environment belongs to the whole process, so a test that calls `t.Setenv` cannot call `t.Parallel`, and the other way round: the test panics with a message that says so.

## t.Context

Since Go 1.24, `t.Context()` returns a context for the test. Pass it to code under test that takes a context:

```go
err := Run(t.Context(), log)
```

The context is canceled just before the cleanup functions run. Goroutines that the test started and that watch the context can stop, and a cleanup function can wait for them. A cleanup that itself needs a context gets a canceled one from `t.Context()`; use `context.WithoutCancel(t.Context())` there.

## Your task

`Run` reads `config.txt` from the directory named by `$APP_HOME` and writes a greeting to a log. `main` shows the setup by hand, with `os.MkdirTemp`, `os.Setenv` and a deferred `os.RemoveAll`.

Write `setupApp(t, config)`, the helper that `TestRun` uses. It should

1. create a new directory with `t.TempDir` and point `APP_HOME` at it with `t.Setenv`;
2. write `config` to `config.txt` in that directory;
3. create `log.txt` there with `os.Create`, register a cleanup that closes it, and return the file.

When something fails, stop the test with `t.Fatal`. `checker_test.go` runs `setupApp` in a subtest and checks, once the subtest has ended, that `APP_HOME` has its old value, that the directory is gone and that the log file is closed.
