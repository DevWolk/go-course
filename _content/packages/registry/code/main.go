package main

import "fmt"

func main() {
	fmt.Println("converters:", Names())

	for _, name := range []string{"c-to-f", "km-to-mi", "kelvin"} {
		conv, ok := Lookup(name)
		if !ok {
			fmt.Println(name, "is not registered")
			continue
		}

		fmt.Printf("%s(100) = %.2f\n", name, conv(100))
	}
}
