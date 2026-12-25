// Package customer keeps the customers of a shop.
package customer

import "lesson/cycle/order"

// Customer is a person who buys things.
type Customer struct {
	Name   string
	Orders []order.Order // what the customer bought before
}

// Discount returns the discount in percent: 10 for a customer who has
// bought for more than 100 euros, 0 for others.
func (c Customer) Discount() int {
	total := 0
	for _, o := range c.Orders {
		total += o.Cents
	}

	if total > 10000 {
		return 10
	}

	return 0
}
