package main

import "errors"

// Nth returns the nth prime number, counting from 1.
func Nth(n int) (int, error) {
	if n < 1 {
		return 0, errors.New("n must be at least 1")
	}
	primes := []int{2}
	for i := 3; len(primes) < n; i += 2 {
		if isPrime(i, primes) {
			primes = append(primes, i)
		}
	}
	return primes[n-1], nil
}

// isPrime reports whether n is prime. primes holds all primes below n in
// ascending order.
func isPrime(n int, primes []int) bool {
	for _, p := range primes {
		if p*p > n {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return true
}
