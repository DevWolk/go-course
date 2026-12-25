package main

// RotationalCipher is an implementation for the rotational cipher exercise.
func RotationalCipher(plain string, shiftKey int) string {
	var cipher []rune
	for _, ru := range plain {
		if ru >= 'A' && ru <= 'Z' {
			ru = rune('A' + (int(ru-'A')+shiftKey)%26)
		} else if ru >= 'a' && ru <= 'z' {
			ru = rune('a' + (int(ru-'a')+shiftKey)%26)
		}
		cipher = append(cipher, ru)
	}

	return string(cipher)
}
