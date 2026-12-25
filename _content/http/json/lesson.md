Most HTTP APIs take JSON in the request body and answer with JSON. The request body is input from outside, so read it with limits.

## Reading the body

This lesson uses `encoding/json`, like most existing code. [JSON, XML and Base64](#/everyday/json-xml-base64) introduces `encoding/json/v2` and lists how the two differ; [JSON in practice](#/everyday/json-in-practice) covers the field tags.

`json.NewDecoder(r.Body).Decode(&v)` works, but by default it is lenient:

- **No size limit.** A client can send a body of any size, and the decoder keeps reading it.
- **Unknown fields are ignored.** `{"title": "x", "priorty": 1}` decodes without an error, so a client's typo goes unnoticed.
- **Only the first value is read.** `Decode` stops after one JSON value. `{"title": "a"} {"title": "b"}` or `{"title": "a"} junk` decodes as if the rest were not there.

Each has a fix:

```go
dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
dec.DisallowUnknownFields()

if err := dec.Decode(&in); err != nil {
	return err
}

switch err := dec.Decode(new(any)); {
case errors.Is(err, io.EOF):
	return nil
case err != nil:
	return fmt.Errorf("after the JSON value: %w", err)
default:
	return errors.New("body must hold a single JSON value")
}
```

`http.MaxBytesReader` returns an error of type `*http.MaxBytesError` once the body goes past the limit, and asks the server to close the connection after the response. The decoder returns that error as it is, so `errors.AsType` finds it and the handler can answer 413 instead of 400.

`DisallowUnknownFields` makes `Decode` fail with `json: unknown field "priorty"`.

The second `Decode` must return `io.EOF`: white space after the value is fine, anything else is an error. Keep the error it returns. A small object followed by a lot of white space goes past the limit only here, and the handler needs the `*http.MaxBytesError` to answer 413. `dec.More()` cannot replace the second `Decode`: it returns false at a closing brace, so `{"title": "a"}}` would pass.

`json.Unmarshal` on a byte slice does this check itself, but it needs the whole body in memory first.

Two more things `encoding/json` does that surprise people: field names match without regard to case, so `{"Title": "x"}` fills the `title` field, and a field missing from the JSON keeps its zero value. Check required values yourself after decoding.

With `encoding/json/v2` one call does the same work:

```go
body := http.MaxBytesReader(w, r.Body, maxBody)
err := json.UnmarshalRead(body, &in, json.RejectUnknownMembers(true))
```

`UnmarshalRead` reads to the end of the body and refuses anything but white space after the value. `RejectUnknownMembers` is its `DisallowUnknownFields`. Names must match exactly, so `{"Title": "x"}` is an unknown member here, and a repeated name is an error.

## Choosing the status code

Decide the status before writing the body. Common ones for a JSON API:

| Code | Constant | When |
| --- | --- | --- |
| 200 | `StatusOK` | the request worked and the body has the result |
| 201 | `StatusCreated` | a new resource was made; `Location` names it |
| 204 | `StatusNoContent` | the request worked and there is no body |
| 400 | `StatusBadRequest` | the body or the query cannot be parsed |
| 404 | `StatusNotFound` | the resource does not exist |
| 413 | `StatusRequestEntityTooLarge` | the body is over the limit |
| 422 | `StatusUnprocessableEntity` | the JSON parses, but a value is not acceptable |
| 500 | `StatusInternalServerError` | a bug or a failure on the server's side |

Use the constants rather than bare numbers. Some APIs answer 400 for invalid values as well; pick one rule and keep to it.

For a 500, log the error on the server and send the client a generic message: the error text can contain file paths, SQL or other internals.

## Writing JSON

Set `Content-Type` before `WriteHeader`, then encode:

```go
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(status)
_ = json.NewEncoder(w).Encode(v)
```

Once `WriteHeader` has run, the status is on its way. If encoding fails after that, the handler cannot send a different status, which is why the error is dropped here. Values that can fail to encode, such as channels or functions, do not belong in a response type.

Give errors one shape across the API, such as `{"error": "..."}`, so clients handle them in one place.

## Your task

`create` adds a todo, and its comment lists the answers it should give.

1. In `decodeJSON`, limit the body to `maxBody` bytes, refuse unknown fields and refuse anything after the first value.
2. In `create`, answer 413 when `errors.AsType` finds a `*http.MaxBytesError`, and 400 for other decode errors.
3. Answer 422 when the title is blank.
4. On success, set `Location: /todos/ID` and answer 201 Created.
