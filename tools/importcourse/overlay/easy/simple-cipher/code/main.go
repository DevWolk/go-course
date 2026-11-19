package main

import "fmt"

// main builds the exercise's ciphers and calls their methods on texts from its tests.
func main() {
	for _, in := range []struct {
		call           string
		cipher         Cipher
		plain, encoded string
	}{
		{"NewCaesar()", NewCaesar(), "iamapandabear", "ldpdsdqgdehdu"},
		{"NewShift(-3)", NewShift(-3), "THE ENEMY IS NEAR", "qebbkbjvfpkbxo"},
		{`NewVigenere("lemon")`, NewVigenere("lemon"), "ATTACKATDAWN", "lxfopvefrnhr"},
	} {
		if in.cipher == nil {
			fmt.Printf("%s = nil\n", in.call)
			continue
		}
		fmt.Printf("%s.Encode(%q) = %q\n", in.call, in.plain, in.cipher.Encode(in.plain))
		fmt.Printf("%s.Decode(%q) = %q\n", in.call, in.encoded, in.cipher.Decode(in.encoded))
	}
}
