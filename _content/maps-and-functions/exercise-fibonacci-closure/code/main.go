package main

import "fmt"

// fibonacci is a function that returns
// a function that returns an int.
func fibonacci() func() int {
	return func() int { return 0 } // TODO: return the next Fibonacci number on each call
}

func main() {
	f := fibonacci()
	for range 10 {
		fmt.Println(f())
	}
}
