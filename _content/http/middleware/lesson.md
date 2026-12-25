Some work belongs to every request, or to a group of them: logging, checking credentials, setting security headers, recovering from panics. Writing it into each handler repeats code and is easy to forget. *Middleware* wraps a handler in another handler that does the shared work and calls the inner one.

In `net/http` middleware is a function from handler to handler:

```go
func(next http.Handler) http.Handler
```

A typical one returns an `http.HandlerFunc` closure:

```go
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY") // before the handler
		next.ServeHTTP(w, r)
		// code here runs after the handler has finished
	})
}
```

Code before `next.ServeHTTP` runs on the way in, code after it on the way out. To stop a request, write an answer and return without calling `next`. Middleware that needs settings, such as a key or a logger, is a function that takes them and returns the middleware: `requireKey("secret")` in the exercise.

## Order

`a(b(h))` runs `a` first, then `b`, then `h`, and returns through `b` and then `a`. The outer middleware sees everything the inner ones do, including requests they refuse. Logging usually goes outside authentication so that refused requests are logged too.

Nested calls get hard to read, so code often has a helper such as `chain(h, a, b)` that means `a(b(h))`. You write it in the exercise.

## Seeing the status code

`ResponseWriter` has no method that returns the status. Middleware that wants to log it passes the handler a wrapper:

```go
type statusRecorder struct {
	http.ResponseWriter
	status int
	sent   bool
}
```

Embedding gives the wrapper the `Header` method of the real writer. The wrapper defines `WriteHeader` to see the code. Two details:

- A handler that calls `Write` without `WriteHeader`, or writes nothing at all, sends 200 without going through the wrapper's `WriteHeader`. So the recorded status has to start at 200.
- Only the first status reaches the client. The server ignores a `WriteHeader` call after the first one or after `Write` ([Handlers](#/http/handlers)). This happens when a handler has written part of the body and then calls `http.Error`: the client has got 200, and a recorder that keeps the last code logs 500. So the wrapper also defines `Write`, notes in `sent` that the status is out, and keeps `status` as it is from then on. The exception is a 1xx code such as 103 Early Hints, which the server sends ahead of the real status.

A wrapper hides any other methods the real writer has. A handler that streams with `w.(http.Flusher)` finds no `Flush` on `statusRecorder`, and the assertion fails. `http.NewResponseController(w)` gets around this: it calls `Unwrap() http.ResponseWriter` on wrappers until it finds a writer with the method. Give your wrappers an `Unwrap` method, as `statusRecorder` has.

## Other details

- Middleware runs concurrently for many requests. Anything it shares must be safe for that. A `*log.Logger` is: it serializes its writes.
- To compare secrets such as API keys, use `crypto/subtle.ConstantTimeCompare`. Its running time depends on the lengths of the inputs but not on how many bytes match, so the timing of the answer does not tell an attacker how much of a guess was right. `==` makes no such promise.
- To pass data from middleware to handlers, such as the authenticated user, store it in the request context and call `next.ServeHTTP(w, r.WithContext(ctx))`.

## Your task

1. `requireKey`: answer 401 Unauthorized and stop when the `X-API-Key` header is not the key.
2. `statusRecorder.WriteHeader`: remember the first code from 200 up, unless `Write` ran before it, and pass every code on, so that the server can report the extra call.
3. `logRequests`: start the recorded status at 200.
4. `chain`: wrap `h` so that `chain(h, a, b)` is `a(b(h))`.
