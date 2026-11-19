package main

import (
	"fmt"
	"math/big"
)

// main calls the exercise's functions on the small example from its tests.
func main() {
	p := big.NewInt(23)

	fmt.Printf("PrivateKey(23) = %v\n", PrivateKey(p))
	fmt.Printf("PublicKey(6, 23, 5) = %v\n", PublicKey(big.NewInt(6), p, 5))
	fmt.Printf("PublicKey(15, 23, 5) = %v\n", PublicKey(big.NewInt(15), p, 5))
	fmt.Printf("SecretKey(6, 19, 23) = %v\n", SecretKey(big.NewInt(6), big.NewInt(19), p))
	fmt.Printf("SecretKey(15, 8, 23) = %v\n", SecretKey(big.NewInt(15), big.NewInt(8), p))

	private, public := NewPair(p, 5)
	fmt.Printf("NewPair(23, 5) = %v, %v\n", private, public)
}
