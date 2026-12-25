[JSON, XML and Base64](#/everyday/json-xml-base64) showed how to encode and decode a struct. A program that exchanges JSON with other programs needs a few more tools: leaving fields out, controlling how a type looks in JSON, and noticing that a field was not sent.

This lesson uses `encoding/json`, like most existing Go code and all later lessons of this course. `encoding/json/v2`, new in Go 1.27, reads the same tags; where the two differ, the text says so.

## Tag options

The `json` tag holds a name and options, separated by commas without spaces:

| Tag | Effect |
| --- | --- |
| `json:"title"` | the name in JSON |
| `json:"note,omitempty"` | leave the field out when it is empty |
| `json:"due,omitzero"` | leave the field out when it has its zero value |
| `json:"id,string"` | write a number inside a JSON string: `"id":"42"` |
| `json:"-"` | never write or read the field |

With a space after the comma the option is unknown: `encoding/json` ignores it, v2 returns an error, and `go vet` reports `suspicious space in struct tag value`.

Use `string` for large integers. JavaScript reads every JSON number as a `float64`, which cannot hold every integer above 2^53: the ID 9007199254740993 would arrive as 9007199254740992. Decoding is then strict as well: `{"id": 42}` without quotes is an error.

Use `-` for a field that must not leave the program, such as a password or a token. An unexported field is left out too.

## omitempty and omitzero

`omitempty` drops `false`, `0`, `""`, a nil pointer or interface, and a slice, map or array of length 0. It never drops a struct, so an unset `time.Time` appears as `"0001-01-01T00:00:00Z"`.

`omitzero` (Go 1.24) drops the zero value of any type, also of a struct. If the type has a method `IsZero() bool`, as `time.Time` has, that method decides. An empty slice that is not nil is not a zero value, so `omitzero` keeps it.

`encoding/json/v2` changes `omitempty`: it drops a field whose *JSON* would be `null`, `""`, `[]` or `{}`. A zero number or `false` is therefore written:

```go
type T struct {
	N int `json:"n,omitempty"`
}
// T{} with encoding/json:    {}
// T{} with encoding/json/v2: {"n":0}
```

`omitzero` means the same in both packages. Use it for numbers, booleans and structs.

Think before you drop a zero at all. When `estimate` is left out, the reader cannot tell "0 minutes" from "not known".

## Nil slices and maps

`encoding/json` writes a nil slice and a nil map as `null`; v2 writes `[]` and `{}`. A client that loops over `tags` often fails on `null`. Set the field to an empty slice before you encode it:

```go
if t.Tags == nil {
	t.Tags = []string{}
}
```

## A type with its own JSON form

`Priority` is an integer in Go, and `"high"` reads better in JSON than `2`. Give the type two methods:

```go
func (p Priority) MarshalText() ([]byte, error)
func (p *Priority) UnmarshalText(text []byte) error
```

`encoding/json` writes the text as a JSON string and passes the string to `UnmarshalText` when it decodes. The quotes are not part of the text. The same methods also work for map keys, `encoding/xml` and `flag.TextVar`.

- `MarshalText` needs a value receiver. With a pointer receiver, `json.Marshal(task)` does not find the method, because it gets a copy whose address it cannot take, and writes the number without an error. (v2 calls the method either way.)
- `UnmarshalText` needs a pointer receiver, because it changes the value. Return an error for a text you do not know; `json.Unmarshal` returns it to its caller.

When the JSON is not a string, such as an object or an array, implement `MarshalJSON() ([]byte, error)` and `UnmarshalJSON([]byte) error` instead. They produce and receive the JSON itself, quotes included.

## Missing or zero

After decoding `{"title": "Read"}` and `{"title": "Read", "estimate": 0}` into an `int` field, both hold 0. To tell them apart, decode into a pointer:

```go
var in struct {
	Estimate *int `json:"estimate"`
}
```

`in.Estimate` stays nil when the field is missing, and points to 0 when the JSON says 0. It is also nil for `"estimate": null`.

A pointer is only needed when the difference matters. For a default value, set the field before decoding: `json.Unmarshal` leaves a field alone when the JSON does not name it.

## Your task

1. Add tags to `Task`, so that its JSON has the names and rules in the comments.
2. Give `Priority` the methods `MarshalText` and `UnmarshalText`. The names are in `priorityNames`; an unknown name is an error that contains the name.
3. In `Encode`, write nil `Tags` as `[]`.
4. `NewTask` must refuse a request without `estimate` and accept `"estimate": 0`. Return an error that names the field.
