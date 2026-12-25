package main

import "fmt"

// price returns what a customer pays. Members get 20 off.
func price(member bool) int {
	total := 100
	if member {
		total := total - 20
		fmt.Println("a member pays", total)
	}
	return total
}

func main() {
	fmt.Println("price(true) =", price(true))

	a, b := 1, 2
	b, c := 5, 6
	fmt.Println(a, b, c)
}
