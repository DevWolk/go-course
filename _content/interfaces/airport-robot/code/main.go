package main

import "fmt"

// main calls the exercise's function and methods on a few inputs. Run shows
// what your code returns now; Check runs the tests.
func main() {
	fmt.Printf("Italian{}.LanguageName() = %q\n", Italian{}.LanguageName())
	fmt.Printf("Italian{}.Greet(%q) = %q\n", "Flora", Italian{}.Greet("Flora"))
	fmt.Printf("SayHello(%q, Italian{}) = %q\n", "Flora", SayHello("Flora", Italian{}))
	fmt.Printf("Portuguese{}.LanguageName() = %q\n", Portuguese{}.LanguageName())
	fmt.Printf("Portuguese{}.Greet(%q) = %q\n", "Fabrício", Portuguese{}.Greet("Fabrício"))
	fmt.Printf("SayHello(%q, Portuguese{}) = %q\n", "Fabrício", SayHello("Fabrício", Portuguese{}))
}
