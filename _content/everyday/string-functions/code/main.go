package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("WelcomeMessage(%q) = %q\n", "Judy", WelcomeMessage("Judy"))
	fmt.Printf("AddBorder(%q, 10) =\n%s\n", "Welcome!", AddBorder("Welcome!", 10))
	fmt.Printf("CleanupMessage(...) = %q\n", CleanupMessage("**************************\n*    BUY NOW, SAVE 10%   *\n**************************"))
}
