package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, name := range []string{"", "Alice", "Bob"} {
		fmt.Printf("ShareWith(%q) = %q\n", name, ShareWith(name))
	}
}
