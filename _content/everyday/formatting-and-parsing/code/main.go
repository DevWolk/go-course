package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Welcome(%q) = %q\n", "Christiane", Welcome("Christiane"))
	fmt.Printf("HappyBirthday(%q, 58) = %q\n", "Frank", HappyBirthday("Frank", 58))
	fmt.Printf("AssignTable(...) =\n%s\n", AssignTable("Christiane", 27, "Frank", "on the left", 23.7834298))
}
