package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"lesson/memdb"
)

// openContacts returns a database of its own for the test, with two contacts:
// Ann with a phone and Bob without.
func openContacts(t *testing.T) (*sql.DB, *memdb.Database) {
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
		"CREATE TABLE contacts (id INTEGER PRIMARY KEY, name TEXT NOT NULL, phone TEXT)",
		"INSERT INTO contacts (name, phone) VALUES ('Ann', '555-0100'), ('Bob', NULL)",
	} {
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	return db, memdb.Get(t.Name())
}

// stored reads the phone of a contact directly from the table.
func stored(t *testing.T, db *sql.DB, id int64) sql.Null[string] {
	t.Helper()

	var phone sql.Null[string]
	if err := db.QueryRowContext(t.Context(), "SELECT phone FROM contacts WHERE id = ?", id).Scan(&phone); err != nil {
		t.Fatalf("read the phone of contact %d: %v", id, err)
	}

	return phone
}

// show returns how a phone looks in SQL.
func show(phone sql.Null[string]) string {
	if !phone.Valid {
		return "NULL"
	}

	return "'" + phone.V + "'"
}

var (
	noPhone  = sql.Null[string]{}
	annPhone = sql.Null[string]{V: "555-0100", Valid: true}
)

func TestGetContact(t *testing.T) {
	db, _ := openContacts(t)

	tests := []struct {
		id   int64
		want Contact
		hint string
	}{
		{id: 1, want: Contact{ID: 1, Name: "Ann", Phone: annPhone}},
		{
			id: 2, want: Contact{ID: 2, Name: "Bob", Phone: noPhone},
			hint: " A string cannot hold NULL: scan the phone into a value of type sql.Null[string].",
		},
	}

	for _, tt := range tests {
		t.Run(tt.want.Name, func(t *testing.T) {
			got, err := GetContact(t.Context(), db, tt.id)
			if err != nil {
				t.Fatalf("GetContact(%d) returned the error %q; want %+v.%s", tt.id, err, tt.want, tt.hint)
			}

			if got != tt.want {
				t.Errorf("GetContact(%d) = %+v; want %+v.%s", tt.id, got, tt.want, tt.hint)
			}
		})
	}

	if _, err := GetContact(t.Context(), db, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetContact(99) returned the error %v; want one that wraps ErrNotFound", err)
	}
}

func TestAddContact(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		want  sql.Null[string]
	}{
		{name: "with a phone", phone: "555-0100", want: annPhone},
		{name: "without a phone", phone: "", want: noPhone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, _ := openContacts(t)

			id, err := AddContact(t.Context(), db, "Eve", tt.phone)
			if err != nil {
				t.Fatalf(`AddContact("Eve", %q) returned the error %q`, tt.phone, err)
			}

			if id != 3 {
				t.Errorf(`AddContact("Eve", %q) = %d; want 3, the ID that the database gave the new row`, tt.phone, id)
			}

			if got := stored(t, db, 3); got != tt.want {
				t.Errorf(`AddContact("Eve", %q) stored the phone %s; want %s. An argument of type sql.Null[string] that is not valid is sent as NULL.`,
					tt.phone, show(got), show(tt.want))
			}
		})
	}
}

func TestSetPhone(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		want  sql.Null[string]
	}{
		{name: "change", phone: "555-0111", want: sql.Null[string]{V: "555-0111", Valid: true}},
		{name: "remove", phone: "", want: noPhone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, _ := openContacts(t)

			if err := SetPhone(t.Context(), db, 1, tt.phone); err != nil {
				t.Fatalf("SetPhone(1, %q) returned the error %q", tt.phone, err)
			}

			if got := stored(t, db, 1); got != tt.want {
				t.Errorf("SetPhone(1, %q) stored the phone %s; want %s", tt.phone, show(got), show(tt.want))
			}

			if got := stored(t, db, 2); got != noPhone {
				t.Errorf("SetPhone(1, %q) changed the phone of contact 2 to %s; want it unchanged", tt.phone, show(got))
			}
		})
	}
}

func TestSetPhoneNotFound(t *testing.T) {
	db, contacts := openContacts(t)

	if err := SetPhone(t.Context(), db, 99, "555-0199"); !errors.Is(err, ErrNotFound) {
		t.Errorf("SetPhone(99, ...) returned the error %v; want one that wraps ErrNotFound. "+
			"An UPDATE that matches no row is not an error for the database: look at RowsAffected.", err)
	}

	errDown := errors.New("database is down")
	contacts.FailStatement(1, errDown)

	if err := SetPhone(t.Context(), db, 1, "555-0111"); !errors.Is(err, errDown) || errors.Is(err, ErrNotFound) {
		t.Errorf("when the database failed with %q, SetPhone returned %v; want an error that wraps the database's error and not ErrNotFound", errDown, err)
	}
}

func TestExecUsesContext(t *testing.T) {
	db, _ := openContacts(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := AddContact(ctx, db, "Eve", ""); !errors.Is(err, context.Canceled) {
		t.Errorf("AddContact with a cancelled context returned the error %v; want context.Canceled", err)
	}

	if err := SetPhone(ctx, db, 1, ""); !errors.Is(err, context.Canceled) {
		t.Errorf("SetPhone with a cancelled context returned the error %v; want context.Canceled", err)
	}
}
