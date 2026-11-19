package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

func main() {
	// A scratch directory: base/secret.txt next to base/data/.
	base, err := os.MkdirTemp("", "root-example-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(base)

	secret := filepath.Join(base, "secret.txt")
	data := filepath.Join(base, "data")

	if err := os.WriteFile(secret, []byte("password\n"), 0o600); err != nil {
		log.Fatal(err)
	}

	if err := os.Mkdir(data, 0o700); err != nil {
		log.Fatal(err)
	}

	// Every name passed to root's methods is resolved inside data.
	root, err := os.OpenRoot(data)
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()

	// MkdirAll, WriteFile and ReadFile on a Root are new in Go 1.25.
	if err := root.MkdirAll("logs/2026", 0o700); err != nil {
		log.Fatal(err)
	}

	if err := root.WriteFile("logs/2026/today.txt", []byte("all good\n"), 0o600); err != nil {
		log.Fatal(err)
	}

	// Names as they might arrive from a user or from an archive.
	names := []string{
		"logs/2026/today.txt",
		"logs/../logs/2026/today.txt", // ".." that stays inside is fine
		"../secret.txt",
		secret, // an absolute path
	}

	for _, name := range names {
		b, err := root.ReadFile(name)
		fmt.Printf("root.ReadFile(%q):\n    %q, %v\n", short(base, name), b, err)
	}

	// A symbolic link inside data that points outside it.
	link := filepath.Join(data, "link")
	if err := os.Symlink(secret, link); err != nil {
		fmt.Println("cannot create a symbolic link here, skipping that part:", err)
		return
	}

	b, err := os.ReadFile(link)
	fmt.Printf("os.ReadFile(link):            %q, %v\n", b, err)

	b, err = fs.ReadFile(os.DirFS(data), "link")
	fmt.Printf("os.DirFS(data), \"link\":       %q, %v\n", b, err)

	b, err = root.ReadFile("link")
	fmt.Printf("root.ReadFile(\"link\"):        %q, %v\n", b, err)

	b, err = fs.ReadFile(root.FS(), "link")
	fmt.Printf("root.FS(), \"link\":            %q, %v\n", b, err)
}

// short replaces the random temporary directory in name with "<base>".
func short(base, name string) string {
	if rel, err := filepath.Rel(base, name); err == nil && filepath.IsAbs(name) {
		return filepath.Join("<base>", rel)
	}

	return name
}
