package main

import "math/big"

// Diffie-Hellman-Merkle key exchange
// Private keys should be generated randomly.

func PrivateKey(p *big.Int) *big.Int {
	return new(big.Int) // TODO: implement
}

func PublicKey(private, p *big.Int, g int64) *big.Int {
	return new(big.Int) // TODO: implement
}

func NewPair(p *big.Int, g int64) (*big.Int, *big.Int) {
	return new(big.Int), new(big.Int) // TODO: implement
}

func SecretKey(private1, public2, p *big.Int) *big.Int {
	return new(big.Int) // TODO: implement
}
