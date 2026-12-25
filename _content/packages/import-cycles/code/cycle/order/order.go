// Package order computes what an order costs.
package order

import "lesson/cycle/customer" // not allowed: customer imports this package

// Order is one purchase.
type Order struct {
	Cents int
}

// Price returns what c pays for o, in cents.
func (o Order) Price(c customer.Customer) int {
	return o.Cents * (100 - c.Discount()) / 100
}
