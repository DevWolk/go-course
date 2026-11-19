package main

import (
	"errors"
	"fmt"
)

// Errors that the Dictionary methods return.
var (
	ErrNotFound         = errors.New("could not find the word")
	ErrWordExists       = errors.New("cannot add the word: it already exists")
	ErrWordDoesNotExist = errors.New("cannot update or delete the word: it does not exist")
)

// Dictionary maps words to their definitions.
type Dictionary map[string]string

// Search returns the definition of word, or ErrNotFound.
func (d Dictionary) Search(word string) (string, error) {
	definition, ok := d[word]
	if !ok {
		return "", ErrNotFound
	}

	return definition, nil
}

// Add adds a new word with its definition. If the word is already there, it
// returns ErrWordExists and keeps the old definition.
func (d Dictionary) Add(word, definition string) error {
	if d.has(word) {
		return ErrWordExists
	}

	d[word] = definition

	return nil
}

// Update replaces the definition of a word that is already there. For any
// other word, it returns ErrWordDoesNotExist and adds nothing.
func (d Dictionary) Update(word, definition string) error {
	if !d.has(word) {
		return ErrWordDoesNotExist
	}

	d[word] = definition

	return nil
}

// Delete removes a word that is there. For any other word, it returns
// ErrWordDoesNotExist.
func (d Dictionary) Delete(word string) error {
	if !d.has(word) {
		return ErrWordDoesNotExist
	}

	delete(d, word)

	return nil
}

func (d Dictionary) has(word string) bool {
	_, ok := d[word]
	return ok
}

func main() {
	d := Dictionary{}

	fmt.Println(d.Add("go", "a programming language"))
	fmt.Println(d.Add("go", "to move"))
	fmt.Println(d.Update("go", "a board game"))
	fmt.Println(d.Update("rust", "iron oxide"))
	fmt.Println(d.Search("go"))
	fmt.Println(d.Delete("go"))
	fmt.Println(d.Search("go"))
}
