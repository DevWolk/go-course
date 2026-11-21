`http.ListenAndServe(addr, h)` is fine for a quick test, but it creates an `http.Server` with every timeout at zero, which means no timeout, and the only way to stop it is to end the process. A service sets the timeouts and shuts down without cutting off requests in progress.

## Timeouts

Configure an `http.Server` directly:

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       10 * time.Second,
	WriteTimeout:      10 * time.Second,
	IdleTimeout:       60 * time.Second,
}
```

- `ReadHeaderTimeout` limits the time to read the request line and headers. Without it, a client can open many connections and send each header a byte at a time, holding server resources for as long as it likes. Always set it.
- `ReadTimeout` limits reading the whole request, body included.
- `WriteTimeout` limits writing the response. The clock starts when the request's headers have been read, so it also covers the time the handler spends working. If a handler takes longer, the client gets no answer at all, only a closed connection, while the handler's `Write` can still report success.
- `IdleTimeout` limits how long a kept-alive connection waits for its next request. If it is zero, `ReadTimeout` is used.

`ReadTimeout` and `WriteTimeout` apply to every request the same way. A server that accepts large uploads or streams long answers may leave them at zero and limit each handler instead, with a context deadline or `http.ResponseController`'s `SetReadDeadline` and `SetWriteDeadline`.

## Graceful shutdown

`srv.Shutdown(ctx)` stops the server in steps: it closes the listeners so no new connections arrive, closes idle connections, and waits for the active ones to finish their requests. If `ctx` ends first, `Shutdown` returns the context's error; `srv.Close()` then closes the connections that are left.

Two details trip people up:

- `Serve` and `ListenAndServe` return `http.ErrServerClosed` as soon as `Shutdown` starts, not when it finishes. If `main` returns at that moment, the program exits and the requests in progress are cut off. Wait for `Shutdown` to return.
- `ErrServerClosed` is the normal result after a shutdown, not a failure. Check for it with `errors.Is`.

`Shutdown` does not cancel the contexts of requests in progress; it waits for them. In the example, the slow handler finishes its work after shutdown has begun. If long handlers should stop early, give them a context that ends at shutdown, for example through the server's `BaseContext` field, which supplies the parent of every request's context.

## Stopping on a signal

A service usually stops when it gets SIGINT (Ctrl+C) or SIGTERM (sent by systemd, Docker or Kubernetes). `signal.NotifyContext` ([Context in APIs](#/context/context-in-apis)) returns a context that ends when one arrives:

```go
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		return err
	}

	return serve(ctx, srv, ln, 10*time.Second)
}
```

`serve` in the example is that loop: it runs `Serve` in a goroutine, waits for the context, and shuts down with a fresh deadline. The context that triggered the shutdown is already done, so the grace period needs a new one; `context.WithoutCancel(ctx)` keeps the values of `ctx` without its cancellation ([Work that must finish](#/context/work-that-must-finish)).

The example cannot wait for Ctrl+C, so it cancels the context itself once a slow request is running. Listening on `127.0.0.1:0` lets the operating system pick a free port, which the program reads back from `ln.Addr()`.

Run it: the slow request finishes after the shutdown has started, and a request after the shutdown is refused.
