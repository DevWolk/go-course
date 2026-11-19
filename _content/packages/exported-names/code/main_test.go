package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

var books = []struct {
	title, author string
	pages         int
	text          string // what fmt should print
	json          string // what json.Marshal should produce
}{
	{
		title: "The Go Programming Language", author: "Donovan and Kernighan", pages: 380,
		text: "The Go Programming Language by Donovan and Kernighan, 380 pages",
		json: `{"Title":"The Go Programming Language","Author":"Donovan and Kernighan","Pages":380}`,
	},
	{
		title: "Notes", author: "Anonymous", pages: 0,
		text: "Notes by Anonymous, 0 pages",
		json: `{"Title":"Notes","Author":"Anonymous","Pages":0}`,
	},
}

func TestFmtUsesString(t *testing.T) {
	for _, tt := range books {
		t.Run(tt.title, func(t *testing.T) {
			b := newBook(tt.title, tt.author, tt.pages)

			if got := fmt.Sprint(b); got != tt.text {
				t.Errorf("fmt.Sprint(book) = %q; want %q. "+
					"fmt calls a method only if it is named String (the fmt.Stringer interface); "+
					"a method named string is invisible to package fmt.", got, tt.text)
			}

			if got, want := fmt.Sprintf("%v", []Book{b}), "["+tt.text+"]"; got != want {
				t.Errorf("fmt.Sprintf(%%v, []Book{book}) = %q; want %q", got, want)
			}
		})
	}
}

func TestJSONSeesFields(t *testing.T) {
	for _, tt := range books {
		t.Run(tt.title, func(t *testing.T) {
			b := newBook(tt.title, tt.author, tt.pages)

			data, err := json.Marshal(b)
			if err != nil {
				t.Fatalf("json.Marshal(book) returned error %v", err)
			}

			if string(data) != tt.json {
				t.Fatalf("json.Marshal(book) = %s; want %s. "+
					"encoding/json reads only exported fields: name them Title, Author and Pages.", data, tt.json)
			}

			var back Book
			if err := json.Unmarshal(data, &back); err != nil {
				t.Fatalf("json.Unmarshal(%s) returned error %v", data, err)
			}

			if back != b {
				t.Errorf("json.Unmarshal(%s) gave %+v; want %+v", data, back, b)
			}
		})
	}
}
