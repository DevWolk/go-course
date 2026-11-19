package main

import "fmt"

// main renders a few inputs from the tests. Run it before and after each
// refactoring step: the output must stay the same.
func main() {
	inputs := []string{
		"This will _be_ __mixed__",
		"## This will be an h2",
		"####### This will not be an h7",
		"* Item 1\n* Item 2",
		"# Header!\n* __Bold Item__\n* _Italic Item_",
		"# Start a list\n* Item 1\n* Item 2\nEnd a list",
	}
	for _, md := range inputs {
		fmt.Printf("Render(%q) = %q\n", md, Render(md))
	}
}
