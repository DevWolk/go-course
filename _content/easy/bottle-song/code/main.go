package main

import (
	"fmt"
	"strings"
)

// main calls the exercise's function on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("Recite(10, 1) =\n%s\n\n", strings.Join(Recite(10, 1), "\n"))
	fmt.Printf("Recite(1, 1) =\n%s\n\n", strings.Join(Recite(1, 1), "\n"))
	fmt.Printf("Recite(3, 3) =\n%s\n", strings.Join(Recite(3, 3), "\n"))
}
