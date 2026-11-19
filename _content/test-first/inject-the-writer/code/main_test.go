package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreet(t *testing.T) {
	var buf bytes.Buffer

	Greet(&buf, "Chris")

	if got, want := buf.String(), "Hello, Chris\n"; got != want {
		t.Errorf("Greet(&buf, %q) wrote %q to buf, want %q. Write the greeting to the io.Writer that Greet gets.",
			"Chris", got, want)
	}
}

func TestGreetHandler(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   string
	}{
		{name: "one word", target: "/greet?name=Elodie", want: "Hello, Elodie\n"},
		{name: "with a space", target: "/greet?name=Ana%20Maria", want: "Hello, Ana Maria\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			GreetHandler(rec, httptest.NewRequest(http.MethodGet, tt.target, nil))

			if rec.Code != http.StatusOK {
				t.Errorf("GET %s: status %d, want %d", tt.target, rec.Code, http.StatusOK)
			}

			if got := rec.Body.String(); got != tt.want {
				t.Errorf("GET %s: body %q, want %q. Call Greet with w and the name parameter of the query.",
					tt.target, got, tt.want)
			}
		})
	}
}
