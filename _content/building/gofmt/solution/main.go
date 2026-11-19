package main

import (
	"errors"
	"fmt"
	"go/format"
	"maps"
	"os"
	"slices"
)

// Format returns src, the text of a Go file, in gofmt style. When src does
// not parse, the error starts with name, so the reader knows which file to fix.
func Format(name, src string) (string, error) {
	out, err := format.Source([]byte(src))
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}

	return string(out), nil
}

// Unformatted works like gofmt -l: it returns the sorted names of the files
// whose source differs from its gofmt form. A file that does not parse is not
// listed; its error is returned, joined with the errors of other such files,
// once every file has been checked.
func Unformatted(files map[string]string) ([]string, error) {
	var (
		names []string
		errs  []error
	)

	// Visit the files in name order, so the result and the errors come out
	// the same way every time.
	for _, name := range slices.Sorted(maps.Keys(files)) {
		out, err := Format(name, files[name])
		if err != nil {
			errs = append(errs, err)
			continue
		}

		if out != files[name] {
			names = append(names, name)
		}
	}

	return names, errors.Join(errs...)
}

const messy = `package main
import ("os"
"fmt")
func main(){
    if len(os.Args)>1 {fmt.Println( "hello,",os.Args[1] )}
}
`

func main() {
	out, err := Format("messy.go", messy)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Print(out)
	fmt.Println()

	names, err := Unformatted(map[string]string{
		"messy.go":  messy,
		"tidy.go":   out,
		"broken.go": "package main\n\nfunc main() {\n",
	})
	fmt.Println("unformatted:", names)
	fmt.Println("errors:", err)
}
