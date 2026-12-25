package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "lesson/memdb" // registers the driver "memdb"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	// One *sql.DB for the whole program, opened at the start.
	db, err := sql.Open("memdb", "shop")
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connect to the shop database: %w", err)
	}

	if err := fill(ctx, db); err != nil {
		return err
	}

	for _, id := range []int64{2, 99} {
		name, price, err := product(ctx, db, id)

		switch {
		case errors.Is(err, sql.ErrNoRows):
			fmt.Printf("product %d: not found\n", id)
		case err != nil:
			return err
		default:
			fmt.Printf("product %d: %s, %d cents\n", id, name, price)
		}
	}

	// Open does not connect, so it does not notice a data source name that
	// the driver cannot use. Ping does.
	broken, err := sql.Open("memdb", "")
	fmt.Println("open:", err)
	fmt.Println("ping:", broken.PingContext(ctx))

	// The driver's package is not imported in this program.
	_, err = sql.Open("postgres", "postgres://localhost/shop")
	fmt.Println("open:", err)

	return nil
}

// product reads one row.
func product(ctx context.Context, db *sql.DB, id int64) (name string, price int64, err error) {
	row := db.QueryRowContext(ctx, "SELECT name, price FROM products WHERE id = ?", id)
	err = row.Scan(&name, &price)

	return name, price, err
}

func fill(ctx context.Context, db *sql.DB) error {
	for _, statement := range []string{
		"CREATE TABLE products (id INTEGER PRIMARY KEY, name TEXT NOT NULL, price INTEGER NOT NULL)",
		"INSERT INTO products (name, price) VALUES ('tea', 450), ('coffee', 890), ('sugar', 120)",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
