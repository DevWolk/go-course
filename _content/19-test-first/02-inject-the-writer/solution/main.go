package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
)

// Greet writes a greeting for name to w.
func Greet(w io.Writer, name string) {
	fmt.Fprintf(w, "Hello, %s\n", name)
}

// GreetHandler answers a request such as /greet?name=Elodie with a greeting
// for the name in the query string.
func GreetHandler(w http.ResponseWriter, r *http.Request) {
	Greet(w, r.URL.Query().Get("name"))
}

func main() {
	Greet(os.Stdout, "Elodie")

	// A real program would pass GreetHandler to http.ListenAndServe. Here a
	// ResponseRecorder plays the client, so the program ends by itself.
	rec := httptest.NewRecorder()
	GreetHandler(rec, httptest.NewRequest(http.MethodGet, "/greet?name=Chris", nil))
	fmt.Printf("HTTP %d: %q\n", rec.Code, rec.Body.String())
}
