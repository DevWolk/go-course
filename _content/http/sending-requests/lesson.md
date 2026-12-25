[HTTP clients](#/http/client) sends a GET request with a fixed URL. A request can also carry data: values in the URL, a body, and headers.

## Values in the URL

Escape every value that you put into a URL. `url.Values` holds the parameters of a query, and `Encode` escapes them and sorts them by name:

```go
query := url.Values{"contains": {"rock & roll"}, "limit": {"10"}}
target := baseURL + "/notes?" + query.Encode() // .../notes?contains=rock+%26+roll&limit=10
```

`"/notes?contains=" + text` works for `milk` and goes wrong for other texts:

| text | what the server does |
| --- | --- |
| `rock&roll` | reads `contains` as `rock`, and a second parameter named `roll` |
| `1+1` | reads `1 1`, because `+` stands for a space in a query |
| `rock & roll` | answers 400 Bad Request, because the spaces break the request line |

For a value inside the path, use `url.PathEscape`: `"/notes/" + url.PathEscape("a/b")` is `/notes/a%2Fb`.

## A JSON body

Encode the value, pass the bytes as the request's body and name the format in `Content-Type`:

```go
body, err := json.Marshal(in)
if err != nil {
	return err
}

req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
if err != nil {
	return err
}
req.Header.Set("Content-Type", "application/json")
```

The body can be any `io.Reader`. Do not put JSON together from strings: a quote or a backslash in a value breaks it, and `json.Marshal` escapes both.

`client.Post(target, contentType, body)` is shorter, but it takes no context.

## A form

HTML forms and many login endpoints use the content type `application/x-www-form-urlencoded`. The body is written like a query, so `url.Values` builds it as well:

```go
form := url.Values{"user": {user}, "password": {password}}

req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(form.Encode()))
if err != nil {
	return err
}
req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
```

`client.PostForm(target, form)` does this in one call, again without a context.

The server parses the form with `ParseForm`:

```go
r.Body = http.MaxBytesReader(w, r.Body, maxForm)

if err := r.ParseForm(); err != nil {
	http.Error(w, "malformed form", http.StatusBadRequest)
	return
}
user := r.PostForm.Get("user")
```

- `r.PostForm` holds the fields of the body. `r.Form` holds those of the query as well. Take a password from `PostForm`: a login with the password in the URL, where it would end up in server logs, then does not work.
- `r.PostFormValue(name)` and `r.FormValue(name)` parse the form for you and return one field, but they drop the parse error.
- `ParseForm` reads the body only for POST, PUT and PATCH, and only when the `Content-Type` is the one above. With another type it returns no error and `PostForm` is empty. If the fields are missing on the server, check that header first.
- Without `MaxBytesReader`, `ParseForm` accepts up to 10 MB.

File uploads use a third format, `multipart/form-data`. The server reads them with `r.FormFile`, and the client builds them with the `mime/multipart` package.

## Headers

`req.Header.Set(name, value)` replaces a header and `Add` adds another value to it. Names are not case-sensitive. An access token usually goes into `Authorization`:

```go
req.Header.Set("Authorization", "Bearer "+token)
```

The exception is `Host`: `req.Header.Set("Host", ...)` has no effect on the request that is sent. Set the field `req.Host` instead.

## Close the body every time

The response to a POST has a body too, even when you need only the status. Close it as in [HTTP clients](#/http/client). A client with several calls does this in one place: in the exercise, every method sends its request through `do`, which closes the body, checks the status and decodes the answer.

## Your task

`API` is a client for a small notes service, which is in `service.go`. Its methods work only for simple values, and `Add` and `Find` do not send the token. Fix them, and the handler for the login form:

1. `Login`: send `user` and `password` as a form in the body instead of the URL.
2. `tokenHandler`: parse the form, answer 400 when that fails, and take the fields from the body only.
3. `Add`: build the body with `json.Marshal`, and set `Content-Type` and `Authorization`.
4. `Find`: escape the text, and set `Authorization`.

Run shows the client talking to the service. The tests check each request that the client sends.
