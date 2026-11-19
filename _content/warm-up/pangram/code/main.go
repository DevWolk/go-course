package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, input := range []string{
		"",
		"the quick brown fox jumps over the lazy dog",
		"a quick movement of the enemy will jeopardize five gunboats",
		"7h3 qu1ck brown fox jumps ov3r 7h3 lazy dog",
		"\"Five quacking Zephyrs jolt my wax bed.\"",
	} {
		fmt.Printf("IsPangram(%q) = %t\n", input, IsPangram(input))
	}
}
