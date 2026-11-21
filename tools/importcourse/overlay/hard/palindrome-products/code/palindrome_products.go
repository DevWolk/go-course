package main

// Product is a palindrome and every pair of factors that gives it.
type Product struct {
	Product        int      // the palindrome
	Factorizations [][2]int // factor pairs, smaller factor first, in ascending order
}

func Products(fmin, fmax int) (Product, Product, error) {
	return Product{}, Product{}, nil // TODO: implement
}
