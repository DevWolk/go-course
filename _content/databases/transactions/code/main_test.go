package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"lesson/memdb"
)

// openBank returns a database of its own for the test, with two accounts:
// 1 holds 1000 and 2 holds 500.
func openBank(t *testing.T) (*sql.DB, *memdb.Database) {
	t.Helper()

	db, err := sql.Open("memdb", t.Name())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = db.Close()
		memdb.Drop(t.Name())
	})

	for _, statement := range []string{
		"CREATE TABLE accounts (id INTEGER PRIMARY KEY, owner TEXT NOT NULL, balance INTEGER NOT NULL)",
		"INSERT INTO accounts (owner, balance) VALUES ('Ann', 1000), ('Bob', 500)",
	} {
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	return db, memdb.Get(t.Name())
}

// checkBalances compares the balances of all accounts, by ID, with want.
func checkBalances(t *testing.T, db *sql.DB, want map[int64]int64) {
	t.Helper()

	rows, err := db.QueryContext(t.Context(), "SELECT id, balance FROM accounts")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	got := map[int64]int64{}

	for rows.Next() {
		var id, balance int64
		if err := rows.Scan(&id, &balance); err != nil {
			t.Fatal(err)
		}

		got[id] = balance
	}

	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	if !maps.Equal(got, want) {
		t.Errorf("the balances are now %v; want %v", got, want)
	}
}

// checkClosed fails the test if a transaction is still open.
func checkClosed(t *testing.T, bank *memdb.Database) {
	t.Helper()

	if n := bank.OpenTx(); n != 0 {
		t.Errorf("Transfer has returned and left %d transaction open, which keeps its connection. "+
			"Put defer tx.Rollback() right after the error check of BeginTx.", n)
	}
}

var unchanged = map[int64]int64{1: 1000, 2: 500}

func TestTransfer(t *testing.T) {
	db, bank := openBank(t)
	before := len(bank.Log())

	err := Transfer(t.Context(), db, 1, 2, 300)
	sent := bank.Log()[before:]

	began, committed := false, false

	for _, s := range sent {
		switch {
		case s.Text == "BEGIN":
			began = true
		case s.Text == "COMMIT":
			committed = true
		case began && !s.InTx:
			t.Errorf("%q ran outside the transaction; call the methods of tx, not those of db", s.Text)
		}
	}

	if err != nil {
		t.Fatalf("Transfer(1, 2, 300) returned the error %q", err)
	}

	switch {
	case !began:
		t.Error("Transfer did not begin a transaction; call db.BeginTx")
	case !committed:
		t.Error("Transfer did not commit its transaction, so its changes are lost; call tx.Commit at the end")
	}

	checkClosed(t, bank)
	checkBalances(t, db, map[int64]int64{1: 700, 2: 800})
}

func TestTransferRefused(t *testing.T) {
	tests := []struct {
		name             string
		from, to, amount int64
		want             error
	}{
		{name: "not enough money", from: 2, to: 1, amount: 501, want: ErrNoMoney},
		{name: "no account to take from", from: 99, to: 1, amount: 10, want: ErrNoMoney},
		{name: "no account to add to", from: 1, to: 99, amount: 10, want: ErrNoAccount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, bank := openBank(t)

			if err := Transfer(t.Context(), db, tt.from, tt.to, tt.amount); !errors.Is(err, tt.want) {
				t.Errorf("Transfer(%d, %d, %d) returned the error %v; want one that wraps %q", tt.from, tt.to, tt.amount, err, tt.want)
			}

			checkClosed(t, bank)
			checkBalances(t, db, unchanged)
		})
	}
}

// TestTransferWhenDatabaseFails lets each statement of a transfer fail in
// turn, BEGIN and COMMIT included.
func TestTransferWhenDatabaseFails(t *testing.T) {
	db, bank := openBank(t)
	before := len(bank.Log())

	if err := Transfer(t.Context(), db, 1, 2, 300); err != nil {
		t.Fatalf("Transfer(1, 2, 300) returned the error %q", err)
	}

	for i, s := range bank.Log()[before:] {
		if s.Text == "ROLLBACK" {
			break
		}

		t.Run(fmt.Sprintf("statement %d %s", i+1, strings.Fields(s.Text)[0]), func(t *testing.T) {
			db, bank := openBank(t)
			errDown := errors.New("database is down")

			bank.FailStatement(i+1, errDown)

			if err := Transfer(t.Context(), db, 1, 2, 300); !errors.Is(err, errDown) {
				t.Errorf("%q failed with %q, but Transfer returned the error %v; want one that wraps the database's error", s.Text, errDown, err)
			}

			checkClosed(t, bank)
			checkBalances(t, db, unchanged)
		})
	}
}

func TestTransferUsesContext(t *testing.T) {
	db, bank := openBank(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := Transfer(ctx, db, 1, 2, 300); !errors.Is(err, context.Canceled) {
		t.Errorf("Transfer with a cancelled context returned the error %v; want context.Canceled", err)
	}

	checkClosed(t, bank)
	checkBalances(t, db, unchanged)
}
