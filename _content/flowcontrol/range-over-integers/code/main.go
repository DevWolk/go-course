package main

import "fmt"

func main() {
	for i := range 5 {
		fmt.Println("range:", i)
	}

	// The same count as code written before Go 1.22 writes it.
	for i := 0; i < 5; i++ {
		fmt.Println("three-part:", i)
	}

	for range 3 {
		fmt.Println("hello")
	}

	// Counting down needs the three-part loop.
	for i := 3; i > 0; i-- {
		fmt.Println(i, "...")
	}
}
