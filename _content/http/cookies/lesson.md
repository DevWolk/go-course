HTTP requests are independent: a request does not say that it comes from the user who logged in a minute ago. A *cookie* adds that. The server sends a `Set-Cookie` header with a name and a value, the browser stores it and sends it back in the `Cookie` header of its next requests to the same server.

## Setting and reading

```go
http.SetCookie(w, &http.Cookie{
	Name:     "session",
	Value:    id,
	Path:     "/",
	MaxAge:   int((12 * time.Hour).Seconds()),
	HttpOnly: true,
	Secure:   true,
	SameSite: http.SameSiteLaxMode,
})
```

- `HttpOnly` hides the cookie from JavaScript, so a script injected into a page cannot steal it.
- `Secure` makes the browser send it over HTTPS only (and to `localhost`).
- `SameSite` limits requests that start on another site. With `Lax` such a request carries the cookie only when the user navigates to your site with a GET, for example by following a link. With `Strict` not even then. `None` always sends it and requires `Secure`.
- `Path: "/"` sends it to the whole site. Without `Path`, a cookie set by `/account/login` goes only to paths below `/account`.
- `MaxAge` is the lifetime in seconds. Without it, or an `Expires` time, the cookie is gone when the browser closes.

Set all of the first three for a session cookie; none of them is on by default in `http.Cookie`.

`SetCookie` adds a header, so call it before `WriteHeader` and before writing the body. It drops a cookie with an invalid name without telling you; `Cookie.Valid` returns the reason.

`r.Cookie("session")` reads a cookie and returns `http.ErrNoCookie` when it is missing. The request carries only the name and the value, and a client can send any value it likes. So put a random ID into the cookie, such as the one from `rand.Text` in `crypto/rand`, and keep the user it belongs to on the server.

To delete a cookie, set it again with the same `Name` and `Path` and `MaxAge: -1`.

An `http.Client` ignores cookies unless you give it a jar: `jar, err := cookiejar.New(nil)`, then `&http.Client{Jar: jar}`.

## Requests from another site

A page on another site can hold a form that posts to yours. If the browser attaches the user's cookie, your server sees a valid session and does what the form asks. This attack is called *cross-site request forgery*, or CSRF. `SameSite` blocks much of it in the browser. `http.CrossOriginProtection`, added in Go 1.25, blocks it on the server:

```go
handler := http.NewCrossOriginProtection().Handler(mux)
```

It is [middleware](#/http/middleware) around the whole router. It looks at two headers that a browser sets and a page cannot change:

- `Sec-Fetch-Site` must be `same-origin` or `none` (the user typed the address). `cross-site` and `same-site`, which another subdomain sends, get 403 Forbidden.
- When `Sec-Fetch-Site` is missing, the host in `Origin` must equal the `Host` header.
- When both are missing, the request passes: it does not come from a current browser. A program such as `curl` has no cookies of your user to abuse.

GET, HEAD and OPTIONS requests always pass, so a handler for them must not change anything. A "delete" link that works with GET stays open to this attack.

If a page on another origin has to call your server, allow it by name: `AddTrustedOrigin("https://admin.example.com")`. It takes the scheme and the host, without a path, and returns an error for anything else.

This protection does not replace the login. It only stops other sites from using it.

## The example

`login` starts a session and `transfer` needs one. Run prints the `Set-Cookie` header and then the answers to four transfers. The third has the right cookie and is refused, because it comes from another site.
