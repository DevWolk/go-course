package main

import (
	"fmt"

	// Change cycle to fixed in both paths, and the program builds.
	"lesson/cycle/customer"
	"lesson/cycle/order"
)

func main() {
	ann := customer.Customer{
		Name:   "Ann",
		Orders: []order.Order{{Cents: 8000}, {Cents: 4000}},
	}

	next := order.Order{Cents: 1000}
	fmt.Println(ann.Name, "pays", next.Price(ann), "cents")
}
