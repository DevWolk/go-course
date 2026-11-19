package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, input := range []string{"robot", "Ramen", "I'm hungry!", "drawer", "子猫"} {
		fmt.Printf("Reverse(%q) = %q\n", input, Reverse(input))
	}
}
