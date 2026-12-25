package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"time"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello over", r.Proto, tls.VersionName(r.TLS.Version))
}

func get(client *http.Client, url string) {
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("  error:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("  error:", err)
		return
	}

	fmt.Printf("  %d %s", resp.StatusCode, body)
}

func main() {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(hello))
	srv.EnableHTTP2 = true                           // http.Server does this on its own; httptest does not
	srv.Config.ErrorLog = log.New(io.Discard, "", 0) // the first client below makes the server log an error
	srv.StartTLS()
	defer srv.Close()

	fmt.Println("a client that does not know the certificate:")

	stranger := &http.Client{Timeout: 5 * time.Second}
	get(stranger, srv.URL)

	fmt.Println("a client that trusts this one certificate:")

	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	get(&http.Client{Transport: transport, Timeout: 5 * time.Second}, srv.URL)

	fmt.Println("srv.Client(), set up by httptest:")
	get(srv.Client(), srv.URL)
}
