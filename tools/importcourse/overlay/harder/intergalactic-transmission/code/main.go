package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	for _, message := range [][]byte{{0x02}, {0x05}, {0xc0, 0x01, 0xc0, 0xde}, []byte("Great!")} {
		fmt.Printf("Transmit([% x]) = [% x]\n", message, Transmit(message))
	}

	for _, received := range [][]byte{
		{0x03, 0x00},
		{0x05, 0x81},
		{0x07, 0x00},
		{0x47, 0xb8, 0x99, 0xac, 0x17, 0xa0, 0x84},
	} {
		decoded, err := Decode(received)
		fmt.Printf("Decode([% x]) = [% x] %q, %v\n", received, decoded, decoded, err)
	}
}
