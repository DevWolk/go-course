package main

import "fmt"

// main runs the examples of this lesson in order.
func main() {
	fmt.Println("== JSON ==")
	exampleJson()
	fmt.Println()
	fmt.Println("== XML ==")
	exampleXml()
	fmt.Println()
	fmt.Println("== Base64 Encoding ==")
	exampleBase64Encoding()
}
