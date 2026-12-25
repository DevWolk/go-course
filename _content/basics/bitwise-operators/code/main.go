package main

import "fmt"

// Each permission is one bit.
const (
	Read    = 1 << 0 // 0b001
	Write   = 1 << 1 // 0b010
	Execute = 1 << 2 // 0b100
)

// Set returns p with every bit of flags set.
func Set(p, flags uint8) uint8 {
	return 0 // TODO: implement
}

// Clear returns p with every bit of flags cleared.
func Clear(p, flags uint8) uint8 {
	return 0 // TODO: implement
}

// Toggle returns p with every bit of flags flipped.
func Toggle(p, flags uint8) uint8 {
	return 0 // TODO: implement
}

// Has reports whether every bit of flags is set in p.
func Has(p, flags uint8) bool {
	return false // TODO: implement
}

// Split returns the upper four and the lower four bits of b, each as a number
// from 0 to 15.
func Split(b uint8) (high, low uint8) {
	return 0, 0 // TODO: implement
}

func main() {
	p := Set(Read, Execute)
	fmt.Printf("Set(Read, Execute)       = %03b\n", p)
	fmt.Printf("Clear(Read|Write, Write) = %03b\n", Clear(Read|Write, Write))
	fmt.Printf("Toggle(Read|Write, Read) = %03b\n", Toggle(Read|Write, Read))
	fmt.Println("Has(Read|Write, Write)   =", Has(Read|Write, Write))

	high, low := Split(0b1010_0011)
	fmt.Printf("Split(0b1010_0011)       = %04b, %04b\n", high, low)
}
