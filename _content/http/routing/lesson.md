`http.ServeMux` is the router in the standard library: it picks a handler for each request by matching the request against *patterns*. Since Go 1.22 a pattern can name a method and contain wildcards:

```go
mux.HandleFunc("GET /items/{id}", getItem)
mux.HandleFunc("DELETE /items/{id}", deleteItem)
mux.HandleFunc("GET /files/{path...}", serveFile)
```

## What a pattern matches

- **Method.** `GET /items` matches only GET, and GET patterns also match HEAD. A pattern without a method, such as `/items`, matches every method.
- **Wildcards.** `{id}` matches one whole path segment. The handler reads it with `r.PathValue("id")`. `/items/7/extra` does not match `/items/{id}`.
- **The rest of the path.** A wildcard that ends in `...` must come last and matches all remaining segments: for `/files/docs/readme.txt`, `r.PathValue("path")` is `docs/readme.txt`.
- **Trailing slash.** A pattern that ends in a slash, such as `/static/`, matches every path that starts with it. A request for `/static` itself is answered with a redirect to `/static/` (status 307), unless you register `/static` as well. `/items` without the slash matches only `/items`. To match a path that ends in a slash and nothing below it, write `/items/{$}`.

## When several patterns match

`/items/latest` matches both `GET /items/latest` and `GET /items/{id}`. The mux picks the *most specific* pattern: the one that matches a strict subset of the requests the other matches. A literal segment is more specific than a wildcard, so `GET /items/latest` wins, and the order of registration does not matter.

Two patterns that overlap where neither is more specific, such as `GET /a/{x}` and `GET /{y}/b`, are a conflict. `Handle` panics when you register the second one, and the message names both patterns and a path they both match. You find out when the program starts, not when a request arrives.

## Errors the mux answers for you

- No pattern matches the path, not even with a slash added: **404 Not Found**.
- A pattern matches the path but not the method: **405 Method Not Allowed**, with an `Allow` header that lists the methods the path accepts.

Older code registers `/items/` and splits `r.URL.Path` by hand, checking `r.Method` in every handler. With method patterns and `PathValue` the router does that work and gets the 404 and 405 answers right.

## Your task

The handlers are written. Make the router serve them.

1. In `routes`, register the five routes listed in its comment.
2. In `get`, read the ID with `r.PathValue("id")`. `remove` already shows how.

Press Check to run the tests. A failing case names the request, what came back, and a hint.
