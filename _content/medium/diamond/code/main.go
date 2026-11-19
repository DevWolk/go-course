package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	diamond, err := Gen('A')
	fmt.Printf("Gen('A') = %q, %v\n", diamond, err)

	diamond, err = Gen('B')
	fmt.Printf("Gen('B') = %q, %v\n", diamond, err)

	diamond, err = Gen('E')
	fmt.Printf("Gen('E') =\n%s\nerror: %v\n", diamond, err)

	diamond, err = Gen('a')
	fmt.Printf("Gen('a') = %q, %v\n", diamond, err)
}
