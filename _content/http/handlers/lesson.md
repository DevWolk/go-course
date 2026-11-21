The rest of this chapter covers `net/http`, the standard library's HTTP server and client.

A server answers each request by calling a *handler*. A handler is anything with a `ServeHTTP` method:

```go
type Handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}
```

`*http.Request` is what the client sent: the method, the URL with its query, the headers and the body. `http.ResponseWriter` is where the handler writes the answer.

Most handlers are plain functions. `http.HandlerFunc` is a function type with a `ServeHTTP` method that calls the function itself, so a conversion turns a function into a `Handler`:

```go
var h http.Handler = http.HandlerFunc(hello)
```

`mux.HandleFunc(pattern, hello)` does that conversion for you; `mux.Handle(pattern, h)` takes any `Handler`. A type with its own `ServeHTTP` method, such as `counter` in the example, is useful when the handler carries state.

## Writing a response

A response has three parts, sent in this order: the status line, the headers, the body. `ResponseWriter` follows that order:

1. `w.Header().Set(...)` to set headers;
2. `w.WriteHeader(code)` to send the status line and the headers;
3. `w.Write(...)`, or `fmt.Fprint(w, ...)`, to send the body.

If you call `Write` without `WriteHeader`, the status is 200 OK. If you set no `Content-Type`, `Write` guesses one from the first 512 bytes with `http.DetectContentType`. Once the headers are sent they cannot change: a header set after the first `Write` is ignored, and a second `WriteHeader` call does nothing except log `http: superfluous response.WriteHeader call`. So decide the status before you write any of the body.

## Each request runs in its own goroutine

The server serves every connection on its own goroutine, so one handler can run many times at once. State that handlers share, like the count in `counter`, needs a mutex or another form of synchronization ([Mutex, RWMutex, atomics and the race detector](#/concurrency-patterns/locks-and-atomics)).

## Running a server

A real program starts the server with `http.ListenAndServe(":8080", mux)`. That call blocks for as long as the server runs, which suits a service but not a lesson that has to finish. The lessons in this chapter start servers with `net/http/httptest` instead, shown in the next lesson, and the last lesson shows how a real server is configured and stopped.

Run the example. Note the 404 for `/missing`: the router answers it, as the routing lesson explains.
