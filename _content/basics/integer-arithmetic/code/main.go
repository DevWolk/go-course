package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(7/2, 7%2, -7/2, -7%2)

	n := 7
	fmt.Println(float64(n)/2, float64(n/2))

	var small int8 = 127
	small++
	fmt.Println("127 + 1 as an int8:", small)

	var unsigned uint8 = 0
	unsigned--
	fmt.Println("0 - 1 as a uint8:", unsigned)

	var big int64 = math.MaxInt64
	fmt.Println(big, "+ 1 =", big+1)

	percent := 130
	fmt.Println(min(3, 1, 2), max(3, 1, 2), max(0, min(percent, 100)))
}
