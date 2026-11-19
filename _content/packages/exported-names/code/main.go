package main

import (
	"encoding/json"
	"fmt"
)

// Book is one entry in a library catalogue.
type Book struct {
	title  string // TODO: encoding/json skips these fields
	author string
	pages  int
}

// string describes the book. TODO: fmt never calls this method.
func (b Book) string() string {
	return fmt.Sprintf("%s by %s, %d pages", b.title, b.author, b.pages)
}

// newBook returns a Book with the given details.
func newBook(title, author string, pages int) Book {
	return Book{title: title, author: author, pages: pages}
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
