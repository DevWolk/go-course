HTTPS is HTTP inside a TLS connection. TLS encrypts the traffic and proves to the client that it talks to the server it asked for. The proof is a *certificate*: a file that names the host and is signed by a certificate authority (CA) that the client trusts.

## The server

Start the server with the certificate and its private key:

```go
srv := &http.Server{Addr: ":443", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
err := srv.ListenAndServeTLS("cert.pem", "key.pem")
```

[Server timeouts and graceful shutdown](#/http/shutdown) explains the timeouts. Nothing changes in the handlers; `r.TLS` is not `nil` on such a connection. The defaults of `crypto/tls` are good: the oldest version it accepts is TLS 1.2. The server also speaks HTTP/2 to clients that support it, without any setup.

- For a public host the certificate comes from a CA such as Let's Encrypt, which issues them free of charge.
- The files are read once, at the start. After you renew the certificate, restart the server, or load it yourself in `TLSConfig.GetCertificate`.
- Often a proxy in front of the program handles HTTPS and passes plain HTTP on to it. Then the program keeps using `ListenAndServe`.

For development you can sign a certificate yourself. Go comes with a program that writes `cert.pem` and `key.pem`:

```
go run "$(go env GOROOT)/src/crypto/tls/generate_cert.go" -host localhost
```

## The client

`http.Client` checks the certificate on its own. A self-signed one has no CA that the client knows, so the request fails:

```
tls: failed to verify certificate: x509: certificate signed by unknown authority
```

Add the certificate, or the CA of your company, to the ones the client trusts:

```go
roots, err := x509.SystemCertPool()
if err != nil {
	return err
}
if !roots.AppendCertsFromPEM(pem) {
	return errors.New("no certificate in the file")
}

transport := http.DefaultTransport.(*http.Transport).Clone()
transport.TLSClientConfig = &tls.Config{RootCAs: roots}
client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
```

Clone `http.DefaultTransport` rather than starting from an empty `http.Transport`: the empty one has no timeouts for connecting, ignores the proxy settings in the environment, and stops using HTTP/2 once you set `TLSClientConfig`.

Do not set `InsecureSkipVerify: true` to make the error go away. The client then accepts any certificate, so anyone on the way can pose as the server, read the passwords and change the answers.

## In tests

`httptest` makes a certificate for you, and `srv.Client()` trusts it:

- With `httptest.NewTestServer(t, h)`, request an `https://` URL through `srv.Client()`. The request goes over TLS on the in-memory network, whatever the host.
- `httptest.NewTLSServer(h)`, or `StartTLS` on a server that has not started, listens on 127.0.0.1.

Both use HTTP/1.1 unless you set `srv.EnableHTTP2 = true` before the start.

## The example

The example starts a server with the certificate of `httptest` and calls it with three clients. The first does not know the certificate and gets the error above. The server notices too: it logs `http: TLS handshake error from ...: remote error: tls: bad certificate`, a line that you will also see in the log of a real server.
