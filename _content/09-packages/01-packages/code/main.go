package main

import (
	"fmt"

	"lesson/stock" // module path "lesson" + directory "stock"
)

func main() {
	inv := stock.New()
	inv.Add("pear", 4)
	inv.Add("apple", 3)
	inv.Add("apple", 2)

	fmt.Print(inv.Report())
	fmt.Println("apples:", inv.Count("apple"))

	// Each of these lines stops the build. Uncomment one to see the error.
	//
	// fmt.Println(inv.counts)
	// fmt.Println(inv.names())
	// inv = &stock.Inventory{counts: map[string]int{}}
}
