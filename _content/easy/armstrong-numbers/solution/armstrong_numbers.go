package main

func order(n int) (result int) {
	for n != 0 {
		result++
		n /= 10
	}
	return result
}

// power returns base to the power of exp. math.Pow returns a float64, which
// cannot hold every integer above 1<<53.
func power(base, exp int) int {
	result := 1
	for range exp {
		result *= base
	}
	return result
}

// IsNumber returns true for an armstrong number
func IsNumber(n int) bool {
	originalNumber := n
	pow := order(n)
	sum := 0
	for n != 0 {
		sum += power(n%10, pow)
		n /= 10
	}
	return originalNumber == sum
}
