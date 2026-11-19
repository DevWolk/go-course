package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	fmt.Printf("KindFromSides(2, 2, 2) = %#v\n", KindFromSides(2, 2, 2))
	fmt.Printf("KindFromSides(3, 4, 4) = %#v\n", KindFromSides(3, 4, 4))
	fmt.Printf("KindFromSides(3, 4, 5) = %#v\n", KindFromSides(3, 4, 5))
	fmt.Printf("KindFromSides(0.4, 0.6, 0.3) = %#v\n", KindFromSides(0.4, 0.6, 0.3))
	fmt.Printf("KindFromSides(1, 1, 3) = %#v\n", KindFromSides(1, 1, 3))
	fmt.Printf("KindFromSides(0, 0, 0) = %#v\n", KindFromSides(0, 0, 0))
}
