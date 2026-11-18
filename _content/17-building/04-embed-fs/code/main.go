package main

import (
	"embed"
	"fmt"
	"os"
)

// greetings holds the files of the greetings directory.
//
// TODO: add a //go:embed directive so the go command fills it.
var greetings embed.FS

// Greeting returns the greeting for lang: the contents of greetings/<lang>.txt
// with surrounding white space removed. For a language without a file the
// error matches fs.ErrNotExist and names lang.
func Greeting(lang string) (string, error) {
	// TODO: read the file from greetings.
	return "", nil
}

// Languages returns the languages that have a greeting, sorted: the names of
// the .txt files in greetings/ without the extension.
func Languages() ([]string, error) {
	// TODO: list the directory in greetings.
	return nil, nil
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
