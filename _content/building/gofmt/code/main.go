package main

import (
	"fmt"
	"os"
)

// Format returns src, the text of a Go file, in gofmt style. When src does
// not parse, the error starts with name, so the reader knows which file to fix.
func Format(name, src string) (string, error) {
	// TODO: format src with format.Source from go/format.
	return src, nil
}

// Unformatted works like gofmt -l: it returns the sorted names of the files
// whose source differs from its gofmt form. A file that does not parse is not
// listed; its error is returned, joined with the errors of other such files,
// once every file has been checked.
func Unformatted(files map[string]string) ([]string, error) {
	// TODO: call Format for each file and compare.
	return nil, nil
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
