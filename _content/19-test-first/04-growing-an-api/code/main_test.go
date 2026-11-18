package main

import (
	"errors"
	"testing"
)

// The tests are in the order they were written. Make them pass one at a time.

func TestSearch(t *testing.T) {
	d := Dictionary{"test": "this is just a test"}

	t.Run("known word", func(t *testing.T) {
		assertDefinition(t, d, "test", "this is just a test")
	})

	t.Run("unknown word", func(t *testing.T) {
		_, err := d.Search("unknown")
		assertError(t, "Search(\"unknown\")", err, ErrNotFound)
	})
}

func TestAdd(t *testing.T) {
	t.Run("new word", func(t *testing.T) {
		d := Dictionary{}

		err := d.Add("test", "this is just a test")

		assertError(t, `Add("test", ...)`, err, nil)
		assertDefinition(t, d, "test", "this is just a test")
	})

	t.Run("existing word", func(t *testing.T) {
		d := Dictionary{"test": "this is just a test"}

		err := d.Add("test", "new definition")

		assertError(t, `Add("test", ...) for a word that is there`, err, ErrWordExists)
		assertDefinition(t, d, "test", "this is just a test")
	})
}

func TestUpdate(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		d := Dictionary{"test": "this is just a test"}

		err := d.Update("test", "new definition")

		assertError(t, `Update("test", ...)`, err, nil)
		assertDefinition(t, d, "test", "new definition")
	})

	t.Run("new word", func(t *testing.T) {
		d := Dictionary{}

		err := d.Update("test", "this is just a test")

		assertError(t, `Update("test", ...) for a word that is not there`, err, ErrWordDoesNotExist)
		assertMissing(t, d, "test")
	})
}

func TestDelete(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		d := Dictionary{"test": "this is just a test", "other": "stays"}

		err := d.Delete("test")

		assertError(t, `Delete("test")`, err, nil)
		assertMissing(t, d, "test")
		assertDefinition(t, d, "other", "stays")
	})

	t.Run("missing word", func(t *testing.T) {
		d := Dictionary{"other": "stays"}

		err := d.Delete("test")

		assertError(t, `Delete("test") for a word that is not there`, err, ErrWordDoesNotExist)
		assertDefinition(t, d, "other", "stays")
	})
}

// assertDefinition checks that word is in d with the definition want.
func assertDefinition(t testing.TB, d Dictionary, word, want string) {
	t.Helper()

	got, err := d.Search(word)
	if err != nil {
		t.Fatalf("Search(%q) returned the error %q; want the definition %q", word, err, want)
	}

	if got != want {
		t.Errorf("Search(%q) = %q, want %q", word, got, want)
	}
}

// assertMissing checks that word is not in d.
func assertMissing(t testing.TB, d Dictionary, word string) {
	t.Helper()

	if got, err := d.Search(word); !errors.Is(err, ErrNotFound) {
		t.Errorf("Search(%q) = %q, %v; want ErrNotFound: the word should not be there", word, got, err)
	}
}

// assertError checks that the error from call matches want; a nil want
// means no error.
func assertError(t testing.TB, call string, got, want error) {
	t.Helper()

	switch {
	case want == nil && got != nil:
		t.Fatalf("%s returned the error %q; want nil", call, got)
	case want != nil && !errors.Is(got, want):
		t.Fatalf("%s returned %v; want the error %q", call, got, want)
	}
}
