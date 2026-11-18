// Package cart sums up a shopping cart.
package cart

import "lesson/shop/internal/pricing" // allowed: cart is inside shop/

// Total returns the price of all items, tax included, in cents.
func Total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += pricing.WithVAT(p)
	}

	return sum
}
