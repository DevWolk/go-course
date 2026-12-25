package main

import "fmt"

func main() {
	for i := 1; ; i++ {
		if i%2 == 0 {
			continue
		}
		if i > 7 {
			break
		}
		fmt.Println("odd:", i)
	}

	// Add up numbers until the sum passes 20.
	sum, count := 0, 0
	for i := range 100 {
		sum += i
		count++
		if sum > 20 {
			break
		}
	}
	fmt.Println("sum:", sum, "after", count, "numbers")
}
