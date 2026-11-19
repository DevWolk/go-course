package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// greetings holds the files of the greetings directory. The directory
// pattern leaves out _notes.txt, which is not a greeting.
//
//go:embed greetings
var greetings embed.FS

// Greeting returns the greeting for lang: the contents of greetings/<lang>.txt
// with surrounding white space removed. For a language without a file the
// error matches fs.ErrNotExist and names lang.
func Greeting(lang string) (string, error) {
	data, err := fs.ReadFile(greetings, "greetings/"+lang+".txt")
	if err != nil {
		return "", fmt.Errorf("greeting for %q: %w", lang, err)
	}

	return strings.TrimSpace(string(data)), nil
}

// Languages returns the languages that have a greeting, sorted: the names of
// the .txt files in greetings/ without the extension.
func Languages() ([]string, error) {
	entries, err := fs.ReadDir(greetings, "greetings")
	if err != nil {
		return nil, err
	}

	var langs []string

	for _, e := range entries {
		if lang, ok := strings.CutSuffix(e.Name(), ".txt"); ok && !e.IsDir() {
			langs = append(langs, lang)
		}
	}

	return langs, nil // fs.ReadDir sorts by name
}

func main() {
	langs, err := Languages()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, lang := range langs {
		g, err := Greeting(lang)
		fmt.Printf("%s: %q %v\n", lang, g, err)
	}

	_, err = Greeting("fr")
	fmt.Println("fr:", err)
}
