package main

// Define the shift and vigenere types here.
// Both types should satisfy the Cipher interface.
type shift int

type vigenere string

func NewCaesar() Cipher {
	return nil // TODO: implement
}

func NewShift(distance int) Cipher {
	return nil // TODO: implement
}

func (c shift) Encode(input string) string {
	return "" // TODO: implement
}

func (c shift) Decode(input string) string {
	return "" // TODO: implement
}

func NewVigenere(key string) Cipher {
	return nil // TODO: implement
}

func (v vigenere) Encode(input string) string {
	return "" // TODO: implement
}

func (v vigenere) Decode(input string) string {
	return "" // TODO: implement
}
