package main

import "fmt"

// main runs the examples of this lesson in order.
func main() {
	fmt.Println("== Tickers ==")
	exampleTickers()
	fmt.Println()
	fmt.Println("== Rate Limiting ==")
	exampleRateLimiting()
}
