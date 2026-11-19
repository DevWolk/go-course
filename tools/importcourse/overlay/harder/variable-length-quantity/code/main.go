package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, input := range [][]uint32{{0x7f}, {0x80}, {0x2000}, {0xffffffff}, {0x40, 0x7f}} {
		fmt.Printf("EncodeVarint(%#v) = %#v\n", input, EncodeVarint(input))
	}

	for _, input := range [][]byte{{0x7f}, {0xc0, 0x0}, {0x8f, 0xff, 0xff, 0xff, 0x7f}, {0xff}} {
		values, err := DecodeVarint(input)
		fmt.Printf("DecodeVarint(%#v) = %#v, %v\n", input, values, err)
	}
}
