// Package order computes what an order costs.
package order

// Order is one purchase.
type Order struct {
	Cents int
}

// Discounter is what Price needs to know about a buyer. customer.Customer
// implements it, and this package does not have to import customer.
type Discounter interface {
	Discount() int // in percent
}

// Price returns what d pays for o, in cents.
func (o Order) Price(d Discounter) int {
	return o.Cents * (100 - d.Discount()) / 100
}
