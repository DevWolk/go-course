package main

import (
	"fmt"
	"os"
)

func swap(x, y string) (string, string) {
	return y, x
}

func main() {
	_, b := swap("hello", "world")
	count := 2
	fmt.Println(b)
}
