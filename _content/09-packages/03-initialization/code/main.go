package main

import (
	"fmt"

	"lesson/config"
)

// total is declared first but depends on price and qty, so Go initializes
// it after them.
var (
	total = value("total", price*qty)
	price = value("price", 3)
	qty   = value("qty", 4)
)

func value(name string, v int) int {
	fmt.Println("main: var", name)
	return v
}

func init() {
	fmt.Println("main: first init, total is", total)
}

func init() {
	fmt.Println("main: second init")
}

func main() {
	fmt.Println("main: main, config.Name is", config.Name)
}
