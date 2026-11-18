package main

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

// awayFromSources runs the test in an empty directory, so a program that
// reads greetings/ from disk instead of from the embedded files fails.
func awayFromSources(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

func TestFilesAreEmbedded(t *testing.T) {
	data, err := fs.ReadFile(greetings, "greetings/en.txt")
	if err != nil {
		t.Fatalf("greetings has no greetings/en.txt (%v). Add a //go:embed directive on the line above the variable.", err)
	}

	if len(data) == 0 {
		t.Fatal("greetings/en.txt in greetings is empty")
	}
}

func TestGreeting(t *testing.T) {
	awayFromSources(t)

	tests := []struct {
		lang string
		want string
	}{
		{lang: "en", want: "Hello"},
		{lang: "de", want: "Hallo"},
		{lang: "es", want: "Hola"},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			got, err := Greeting(tt.lang)
			if err != nil {
				t.Fatalf("Greeting(%q) returned the error %q. Read the file from the greetings variable, not from disk.", tt.lang, err)
			}

			if got != tt.want {
				t.Errorf("Greeting(%q) = %q; want %q (the file's contents without the trailing newline)", tt.lang, got, tt.want)
			}
		})
	}
}

func TestGreetingMissing(t *testing.T) {
	awayFromSources(t)

	tests := []struct {
		name string
		lang string
		hint string
	}{
		{name: "no such file", lang: "fr", hint: "return the error from reading the file, wrapped with %w if you add context"},
		{name: "underscore file", lang: "_notes", hint: "_notes.txt is not a greeting; a directory pattern leaves it out, a glob like greetings/* does not"},
		{name: "outside the directory", lang: "../main", hint: "the name must stay inside greetings/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Greeting(tt.lang)

			switch {
			case err == nil:
				t.Errorf("Greeting(%q) = %q, nil; want an error that matches fs.ErrNotExist. Hint: %s", tt.lang, got, tt.hint)
			case !errors.Is(err, fs.ErrNotExist):
				t.Errorf("Greeting(%q) returned %q; errors.Is(err, fs.ErrNotExist) is false. Hint: %s", tt.lang, err, tt.hint)
			case !strings.Contains(err.Error(), tt.lang):
				t.Errorf("Greeting(%q) returned %q; the message should name %q", tt.lang, err, tt.lang)
			}
		})
	}
}

func TestLanguages(t *testing.T) {
	awayFromSources(t)

	got, err := Languages()
	if err != nil {
		t.Fatalf("Languages() returned the error %q", err)
	}

	want := []string{"de", "en", "es"}
	if !slices.Equal(got, want) {
		hint := "list greetings/ with fs.ReadDir and drop the .txt extension"
		if slices.Contains(got, "_notes") {
			hint = "_notes.txt is not a greeting; embed the directory with //go:embed greetings so the go command leaves it out"
		}

		t.Errorf("Languages() = %q; want %q. Hint: %s", got, want, hint)
	}
}
