package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("ParseCard(%q) = %d\n", "ace", ParseCard("ace"))
	fmt.Printf("ParseCard(%q) = %d\n", "seven", ParseCard("seven"))
	fmt.Printf("ParseCard(%q) = %d\n", "king", ParseCard("king"))
	fmt.Printf("FirstTurn(%q, %q, %q) = %q\n", "ace", "ace", "ace", FirstTurn("ace", "ace", "ace"))
	fmt.Printf("FirstTurn(%q, %q, %q) = %q\n", "ace", "jack", "five", FirstTurn("ace", "jack", "five"))
	fmt.Printf("FirstTurn(%q, %q, %q) = %q\n", "ten", "seven", "ace", FirstTurn("ten", "seven", "ace"))
	fmt.Printf("FirstTurn(%q, %q, %q) = %q\n", "two", "five", "king", FirstTurn("two", "five", "king"))
}
