package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
)

// The go command reads these files at build time and stores them in the
// binary. The program does not need them on disk when it runs.

//go:embed version.txt
var version string

//go:embed static/index.html
var indexPage []byte

//go:embed static
var static embed.FS

func main() {
	fmt.Printf("version.txt as a string: %q\n", version)
	fmt.Printf("index.html as []byte: %d bytes\n", len(indexPage))
	fmt.Println()

	fmt.Println("Files in the embed.FS:")

	err := fs.WalkDir(static, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}

		if d.IsDir() {
			path += "/"
		}

		fmt.Println(" ", path)

		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println()

	// fs.Sub makes static/ the root, so names no longer start with "static/".
	site, err := fs.Sub(static, "static")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	css, err := fs.ReadFile(site, "css/site.css")
	fmt.Printf("css/site.css: %q, err: %v\n", css, err)

	_, err = fs.ReadFile(site, "_draft.html")
	fmt.Println("_draft.html:", err)
	fmt.Println()

	// A web server serves the same files. httptest calls the handler
	// directly, without opening a port.
	handler := http.FileServerFS(site)

	for _, path := range []string{"/", "/css/site.css", "/_draft.html"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		fmt.Printf("GET %-14s %d %s\n", path, rec.Code, rec.Header().Get("Content-Type"))
	}
}
