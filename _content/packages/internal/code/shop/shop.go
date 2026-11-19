// Package shop sells things.
package shop

import (
	"fmt"

	"lesson/shop/cart"
	"lesson/shop/internal/pricing" // allowed: shop is the parent of internal/
)

// Price formats the price of one item, tax included.
func Price(cents int) string {
	return euros(pricing.WithVAT(cents))
}

// Checkout formats the total of a cart, tax included.
func Checkout(prices ...int) string {
	return euros(cart.Total(prices...))
}

func euros(cents int) string {
	return fmt.Sprintf("€%d.%02d", cents/100, cents%100)
}
