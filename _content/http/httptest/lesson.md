A handler is a function of a `ResponseWriter` and a `*Request`, so a test can call it like any other function. The `net/http/httptest` package supplies the two arguments, and a real server when you need one.

## ResponseRecorder

`httptest.NewRequest(method, target, body)` builds an incoming request. The target can be a bare path such as `/greet?name=Ann`. On bad input it panics instead of returning an error, which is fine in a test. `httptest.NewRequestWithContext` does the same with a context, usually `t.Context()` in a test.

`httptest.NewRecorder()` returns a `ResponseWriter` that keeps what the handler wrote. After the handler returns, `rec.Result()` gives an `*http.Response` like the one a client would get:

```go
func TestGreet(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/greet?name=Ann", nil)
	rec := httptest.NewRecorder()

	greet(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("GET /greet?name=Ann: status %d; want 200", res.StatusCode)
	}
	if got := rec.Body.String(); got != "hello, Ann\n" {
		t.Errorf("GET /greet?name=Ann: body %q; want %q", got, "hello, Ann\n")
	}
}
```

Read the headers from `rec.Result().Header`, not from `rec.Header()`. `rec.Header()` is the live map the handler writes to, so it also shows headers set after the body started, which a client never receives. The `late` handler in the example shows the difference.

No network is involved, so these tests are fast. Pass the router (`mux.ServeHTTP(rec, req)`) instead of a single handler to test routing as well.

## Server

`httptest.NewServer(handler)` starts a real HTTP server on a free port of 127.0.0.1 and returns at once. `srv.URL` is its base URL, such as `http://127.0.0.1:37715`. Use it when the code under test is an HTTP *client*, or when you want the whole path through TCP, headers and all.

```go
srv := httptest.NewServer(mux)
t.Cleanup(srv.Close)

resp, err := srv.Client().Get(srv.URL + "/greet?name=Bob")
```

`srv.Client()` returns a client set up for this server. `srv.Close` stops the server and waits until all outstanding requests have finished, so a handler that never returns makes `Close` hang. Handlers in tests should stop when `r.Context()` is done.

In a test, prefer `httptest.NewTestServer(t, handler)`, added in Go 1.27. It serves over an in-memory network, fails the test when the handler panics and shuts the server down when the test ends, so it needs no `t.Cleanup`:

```go
srv := httptest.NewTestServer(t, mux)
client := srv.Client() // the first call to Client sets srv.URL

resp, err := client.Get(srv.URL + "/greet?name=Bob")
```

- `srv.URL` is empty until the first call to `Client`, `Start` or `StartTLS`. Take the client first, in a statement of its own. In a single call such as `fetch(srv.Client(), srv.URL)`, Go does not say whether the field is read before or after `Client` runs.
- Only `srv.Client()` reaches the in-memory server, and it sends every request there, whatever the host. `srv.URL` is `http://example.com`, so any other client goes to the real example.com.
- When the code under test brings its own client, call `srv.Start()`. The server then listens on 127.0.0.1 like one from `NewServer`.

`NewServer` is what code written before Go 1.27 uses, and what a program without a `t` has to use.

## In this course

The exercises in this chapter are checked by tests built from these two tools. When a test fails, its message names the request it sent and what came back. Open the test file to see the full request.

Run the example. It calls a handler through a recorder, then through a real server.
