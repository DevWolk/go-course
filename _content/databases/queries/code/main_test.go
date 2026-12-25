package main

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"lesson/memdb"
)

// openShop returns a database of its own for the test, with three orders.
func openShop(t *testing.T) (*sql.DB, *memdb.Database) {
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
		"CREATE TABLE orders (id INTEGER PRIMARY KEY, customer TEXT NOT NULL, total INTEGER)",
		"INSERT INTO orders (customer, total) VALUES ('Ann', 1250), ('O''Brien', 400), ('Ann', 3100)",
	} {
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	return db, memdb.Get(t.Name())
}

func TestOrdersFor(t *testing.T) {
	tests := []struct {
		name     string
		customer string
		want     []Order
		hint     string
	}{
		{
			name: "two orders", customer: "Ann",
			want: []Order{{ID: 1, Customer: "Ann", Total: 1250}, {ID: 3, Customer: "Ann", Total: 3100}},
		},
		{name: "no orders", customer: "Bob", want: nil},
		{
			name: "a quote in the name", customer: "O'Brien",
			want: []Order{{ID: 2, Customer: "O'Brien", Total: 400}},
			hint: "The quote ends the SQL text early. Write WHERE customer = ? and pass customer as an argument.",
		},
		{
			name: "SQL in the name", customer: "nobody' OR '1'='1", want: nil,
			hint: "The name was read as SQL, and everybody's orders came back. Write WHERE customer = ? and pass customer as an argument.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, _ := openShop(t)

			got, err := OrdersFor(t.Context(), db, tt.customer)
			if err != nil {
				t.Fatalf("OrdersFor(%q) returned the error %q; want %v. %s", tt.customer, err, tt.want, tt.hint)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("OrdersFor(%q) = %v; want %v. %s", tt.customer, got, tt.want, tt.hint)
			}
		})
	}
}

func TestOrdersForUsesPlaceholder(t *testing.T) {
	db, shop := openShop(t)

	if _, err := OrdersFor(t.Context(), db, "Ann"); err != nil {
		t.Fatalf(`OrdersFor("Ann") returned the error %q`, err)
	}

	sent := shop.Log()

	if last := sent[len(sent)-1]; strings.Contains(last.Text, "Ann") {
		t.Errorf("the database received the statement %q: the name is part of the SQL. "+
			"Send the same text for every customer, with ? in the place of the name, and pass the name as an argument.", last.Text)
	}
}

// TestOrdersForClosesRows reads an order whose total is NULL, which does not
// fit into an int64, so that Scan fails before the loop has reached the end.
func TestOrdersForClosesRows(t *testing.T) {
	db, shop := openShop(t)

	if _, err := db.ExecContext(t.Context(), "INSERT INTO orders (customer, total) VALUES ('Eve', NULL)"); err != nil {
		t.Fatal(err)
	}

	if orders, err := OrdersFor(t.Context(), db, "Eve"); err == nil {
		t.Errorf("OrdersFor(\"Eve\") = %v and no error; want the error that Scan returns for the NULL in total", orders)
	}

	if n := shop.OpenRows(); n != 0 {
		t.Errorf("after an error from Scan, %d query result is still open and keeps its connection. "+
			"Put defer rows.Close() right after the error check of the query.", n)
	}
}

func TestOrdersForReportsBrokenRead(t *testing.T) {
	db, shop := openShop(t)
	errBroken := errors.New("connection reset")

	shop.FailRows(1, errBroken) // the first order arrives, the second does not

	orders, err := OrdersFor(t.Context(), db, "Ann")

	switch {
	case err == nil:
		t.Errorf("the connection broke after the first of two orders, but OrdersFor returned %v and no error. "+
			"rows.Next returns false for an error as well as at the end: check rows.Err() after the loop.", orders)
	case !errors.Is(err, errBroken):
		t.Errorf("OrdersFor returned the error %q; want one that wraps %q, which rows.Err() returns", err, errBroken)
	}
}

func TestFindOrder(t *testing.T) {
	db, shop := openShop(t)

	want := Order{ID: 2, Customer: "O'Brien", Total: 400}
	if got, err := FindOrder(t.Context(), db, 2); err != nil || got != want {
		t.Errorf("FindOrder(2) = %v, %v; want %v, <nil>", got, err, want)
	}

	if _, err := FindOrder(t.Context(), db, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("FindOrder(99) returned the error %v; want one that wraps ErrNotFound. "+
			"Scan returns sql.ErrNoRows when there is no row.", err)
	}

	errDown := errors.New("database is down")
	shop.FailStatement(1, errDown)

	_, err := FindOrder(t.Context(), db, 2)
	if errors.Is(err, ErrNotFound) || !errors.Is(err, errDown) {
		t.Errorf("when the database failed with %q, FindOrder returned %v; want an error that wraps the database's error "+
			"and not ErrNotFound. Return ErrNotFound only for sql.ErrNoRows.", errDown, err)
	}
}

func TestQueriesUseContext(t *testing.T) {
	db, _ := openShop(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := OrdersFor(ctx, db, "Ann"); !errors.Is(err, context.Canceled) {
		t.Errorf("OrdersFor with a cancelled context returned the error %v; want context.Canceled. Use db.QueryContext(ctx, ...).", err)
	}

	if _, err := FindOrder(ctx, db, 2); !errors.Is(err, context.Canceled) {
		t.Errorf("FindOrder with a cancelled context returned the error %v; want context.Canceled. Use db.QueryRowContext(ctx, ...).", err)
	}
}
