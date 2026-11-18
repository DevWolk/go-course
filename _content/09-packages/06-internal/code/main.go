package main

import (
	"fmt"

	"lesson/shop"
	"lesson/shop/internal/pricing" // not allowed: main is outside shop/
)

func main() {
	fmt.Println("one book:", shop.Price(1500))
	fmt.Println("checkout:", shop.Checkout(1500, 250))

	// Delete this line and the pricing import above, and the program runs.
	fmt.Println("tax on €10:", pricing.WithVAT(1000)-1000)
}
