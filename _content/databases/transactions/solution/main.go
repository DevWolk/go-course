package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "lesson/memdb"
)

var (
	// ErrNoMoney reports that an account does not exist or holds less than
	// the amount.
	ErrNoMoney = errors.New("no such account or not enough money")
	// ErrNoAccount reports that the account that should get the money does
	// not exist.
	ErrNoAccount = errors.New("no such account")
)

// Transfer moves amount cents from one account to another. If it returns an
// error, no balance has changed.
func Transfer(ctx context.Context, db *sql.DB, from, to, amount int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	defer tx.Rollback() // does nothing after Commit

	n, err := update(ctx, tx, "UPDATE accounts SET balance = balance - ? WHERE id = ? AND balance >= ?", amount, from, amount)
	if err != nil {
		return fmt.Errorf("take %d from account %d: %w", amount, from, err)
	}

	if n == 0 {
		return fmt.Errorf("take %d from account %d: %w", amount, from, ErrNoMoney)
	}

	n, err = update(ctx, tx, "UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, to)
	if err != nil {
		return fmt.Errorf("add %d to account %d: %w", amount, to, err)
	}

	if n == 0 {
		return fmt.Errorf("add %d to account %d: %w", amount, to, ErrNoAccount)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}

	return nil
}

// update runs a statement and returns how many rows it changed.
func update(ctx context.Context, tx *sql.Tx, query string, args ...any) (int64, error) {
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	db, err := sql.Open("memdb", "bank")
	if err != nil {
		return err
	}
	defer db.Close()

	for _, statement := range []string{
		"CREATE TABLE accounts (id INTEGER PRIMARY KEY, owner TEXT NOT NULL, balance INTEGER NOT NULL)",
		"INSERT INTO accounts (owner, balance) VALUES ('Ann', 1000), ('Bob', 500)",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	for _, to := range []int64{2, 99} {
		fmt.Printf("Transfer(1, %d, 300): %v\n", to, Transfer(ctx, db, 1, to, 300))

		var total int64
		if err := db.QueryRowContext(ctx, "SELECT SUM(balance) FROM accounts").Scan(&total); err != nil {
			return err
		}

		fmt.Println("money in all accounts:", total)
	}

	return nil
}
