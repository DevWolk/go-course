package main

import "fmt"

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	for _, remark := range []string{
		"Does this cryogenic chamber make me look fat?",
		"WATCH OUT!",
		"WHAT'S GOING ON?",
		"",
		"Tom-ay-to, tom-aaaah-to.",
	} {
		fmt.Printf("Hey(%q) = %q\n", remark, Hey(remark))
	}
}
