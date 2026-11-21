package main

import (
	"crypto/rand"
	"math/big"
)

var two = big.NewInt(2)

// PrivateKey returns a random private key greater than 1 and less than p.
func PrivateKey(p *big.Int) *big.Int {
	n, err := rand.Int(rand.Reader, new(big.Int).Sub(p, two))
	if err != nil {
		panic(err) // reading from crypto/rand.Reader failed
	}
	return n.Add(n, two)
}

// PublicKey returns g to the power of private, modulo p.
func PublicKey(private, p *big.Int, g int64) *big.Int {
	return new(big.Int).Exp(big.NewInt(g), private, p)
}

// NewPair returns a new private key and its public key.
func NewPair(p *big.Int, g int64) (private, public *big.Int) {
	private = PrivateKey(p)
	return private, PublicKey(private, p, g)
}

// SecretKey returns the secret shared by the owner of private1 and the
// owner of public2.
func SecretKey(private1, public2, p *big.Int) *big.Int {
	return new(big.Int).Exp(public2, private1, p)
}
