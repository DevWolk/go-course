package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "lesson/memdb"
)

// Order is one row of the table orders.
type Order struct {
	ID       int64
	Customer string
	Total    int64 // in cents
}

// ErrNotFound reports that there is no order with the wanted ID.
var ErrNotFound = errors.New("no such order")

// OrdersFor returns the orders of customer, ordered by ID.
//
// A failure at any point, also while the rows are being read, is an error.
func OrdersFor(ctx context.Context, db *sql.DB, customer string) ([]Order, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, customer, total FROM orders WHERE customer = ? ORDER BY id", customer)
	if err != nil {
		return nil, fmt.Errorf("orders for %q: %w", customer, err)
	}
	defer rows.Close()

	var orders []Order

	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.Customer, &o.Total); err != nil {
			return nil, fmt.Errorf("orders for %q: %w", customer, err)
		}

		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("orders for %q: %w", customer, err)
	}

	return orders, nil
}

// FindOrder returns the order with the given ID, or an error that wraps
// ErrNotFound if there is none.
func FindOrder(ctx context.Context, db *sql.DB, id int64) (Order, error) {
	var o Order

	err := db.QueryRowContext(ctx, "SELECT id, customer, total FROM orders WHERE id = ?", id).
		Scan(&o.ID, &o.Customer, &o.Total)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, fmt.Errorf("order %d: %w", id, ErrNotFound)
	}

	if err != nil {
		return Order{}, fmt.Errorf("order %d: %w", id, err)
	}

	return o, nil
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	db, err := sql.Open("memdb", "shop")
	if err != nil {
		return err
	}
	defer db.Close()

	for _, statement := range []string{
		"CREATE TABLE orders (id INTEGER PRIMARY KEY, customer TEXT NOT NULL, total INTEGER)",
		"INSERT INTO orders (customer, total) VALUES ('Ann', 1250), ('Bob', 400), ('Ann', 3100)",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	// The second name could come from a form on a web page.
	for _, customer := range []string{"Ann", "nobody' OR '1'='1", "O'Brien"} {
		orders, err := OrdersFor(ctx, db, customer)
		fmt.Printf("OrdersFor(%q) = %v, %v\n", customer, orders, err)
	}

	o, err := FindOrder(ctx, db, 2)
	fmt.Println("FindOrder(2) =", o, err)

	_, err = FindOrder(ctx, db, 99)
	fmt.Println("FindOrder(99):", err)

	return nil
}
