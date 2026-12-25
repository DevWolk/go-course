package main

import "fmt"

func main() {
	fmt.Println("gopher", 3, 2.5, true)

	fmt.Printf("%v %v %v %v\n", "gopher", 3, 2.5, true)
	fmt.Printf("%T %T %T %T\n", "gopher", 3, 2.5, true)

	fmt.Printf("%d apples cost %.2f\n", 3, 4.5)
	fmt.Printf("%g and %.2f\n", 2.0/3, 2.0/3)
	fmt.Printf("%s and %q\n", "gopher", "gopher")
	fmt.Printf("%d%% done\n", 75)
}
