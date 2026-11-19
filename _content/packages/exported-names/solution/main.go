package main

import (
	"encoding/json"
	"fmt"
)

// Book is one entry in a library catalogue.
type Book struct {
	Title  string
	Author string
	Pages  int
}

// String describes the book. fmt calls it because Book now implements
// fmt.Stringer.
func (b Book) String() string {
	return fmt.Sprintf("%s by %s, %d pages", b.Title, b.Author, b.Pages)
}

// newBook returns a Book with the given details.
func newBook(title, author string, pages int) Book {
	return Book{Title: title, Author: author, Pages: pages}
}

func main() {
	b := newBook("The Go Programming Language", "Donovan and Kernighan", 380)

	fmt.Println(b)

	data, err := json.Marshal(b)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(string(data))
}
