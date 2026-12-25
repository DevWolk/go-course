package main

import "fmt"

func main() {
	// break leaves the switch; the loop goes on with 3 and 4.
	for i := range 5 {
		switch i {
		case 2:
			break
		default:
			fmt.Println("break:", i)
		}
	}

	// break loop leaves the loop.
loop:
	for i := range 5 {
		switch i {
		case 2:
			break loop
		default:
			fmt.Println("break loop:", i)
		}
	}

	// continue numbers goes on with the next n.
numbers:
	for n := 2; n < 15; n++ {
		for d := 2; d < n; d++ {
			if n%d == 0 {
				continue numbers
			}
		}
		fmt.Println(n, "is prime")
	}

	switch n := 1; n {
	case 1:
		fmt.Println("one")
		fallthrough
	case 2:
		fmt.Println("one or two")
	case 3:
		fmt.Println("three")
	}
}
