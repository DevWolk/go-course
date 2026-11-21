package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxBody = 16 // bytes

// readBody reads at most maxBody bytes. It asks LimitReader for one byte
// more, so a body that is too long can be told apart from one that fits.
func readBody(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBody+1))
	if err != nil {
		return nil, err
	}

	if len(data) > maxBody {
		return nil, fmt.Errorf("body is longer than %d bytes", maxBody)
	}

	return data, nil
}

func main() {
	// io.Copy: from any Reader to any Writer until io.EOF.
	n, err := io.Copy(os.Stdout, strings.NewReader("copied to stdout\n"))
	fmt.Println("Copy:", n, err)

	// io.ReadAll with a limit.
	for _, body := range []string{"short body", "a body that is far too long"} {
		data, err := readBody(strings.NewReader(body))
		fmt.Printf("readBody: %q, %v\n", data, err)
	}

	// io.MultiWriter: one copy goes to the buffer and into the hash.
	var saved bytes.Buffer

	hash := sha256.New() // a hash.Hash is an io.Writer
	if _, err := io.Copy(io.MultiWriter(&saved, hash), strings.NewReader("watch data")); err != nil {
		fmt.Println("MultiWriter:", err)
		return
	}

	fmt.Printf("MultiWriter: saved %q, sha256 %x...\n", saved.String(), hash.Sum(nil)[:4])

	// io.TeeReader: whatever is read through it is also written to hash2.
	hash2 := sha256.New()
	data, _ := io.ReadAll(io.TeeReader(strings.NewReader("watch data"), hash2))
	fmt.Printf("TeeReader: read %q, sha256 %x...\n", data, hash2.Sum(nil)[:4])

	// io.MultiReader: several readers one after another.
	all, _ := io.ReadAll(io.MultiReader(strings.NewReader("header|"), strings.NewReader("body")))
	fmt.Printf("MultiReader: %q\n", all)

	// io.Pipe: a goroutine writes, the main goroutine reads. Each Write
	// waits until a Read has taken the data.
	pr, pw := io.Pipe()

	go func() {
		for i := 1; i <= 3; i++ {
			fmt.Fprintf(pw, "line %d\n", i)
		}
		// The reader sees this error instead of io.EOF. Close() would end
		// the stream normally.
		pw.CloseWithError(errors.New("producer stopped"))
	}()

	n, err = io.Copy(os.Stdout, pr)
	fmt.Println("Pipe:", n, err)
}
