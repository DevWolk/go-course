package main

// IsValidISBN reports whether isbn is a valid ISBN-10. Dashes are ignored.
// The check character X stands for 10 and may only come last.
func IsValidISBN(isbn string) bool {
	sum, n := 0, 0
	for _, r := range isbn {
		switch {
		case r == '-':
			continue
		case r >= '0' && r <= '9':
			sum += (10 - n) * int(r-'0')
		case r == 'X' && n == 9:
			sum += 10
		default:
			return false
		}
		n++
	}
	return n == 10 && sum%11 == 0
}
