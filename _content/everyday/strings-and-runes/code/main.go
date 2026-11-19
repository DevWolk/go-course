package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Application(%q) = %q\n", "❗ recommended product", Application("❗ recommended product"))
	fmt.Printf("Application(%q) = %q\n", "executed search 🔍", Application("executed search 🔍"))
	fmt.Printf("Replace(%q, '❗', '?') = %q\n", "please replace '❗' with '?'", Replace("please replace '❗' with '?'", '❗', '?'))
	fmt.Printf("WithinLimit(%q, 7) = %t\n", "hello❗", WithinLimit("hello❗", 7))
}
