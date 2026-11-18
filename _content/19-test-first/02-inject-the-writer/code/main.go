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
	fmt.Printf("Hello, %s\n", name) // TODO: write to w, not to standard output
}

// GreetHandler answers a request such as /greet?name=Elodie with a greeting
// for the name in the query string.
func GreetHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: greet the name from r.URL.Query() into w
}

func main() {
	Greet(os.Stdout, "Elodie")

	// A real program would pass GreetHandler to http.ListenAndServe. Here a
	// ResponseRecorder plays the client, so the program ends by itself.
	rec := httptest.NewRecorder()
	GreetHandler(rec, httptest.NewRequest(http.MethodGet, "/greet?name=Chris", nil))
	fmt.Printf("HTTP %d: %q\n", rec.Code, rec.Body.String())
}
