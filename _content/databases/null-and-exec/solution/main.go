package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "lesson/memdb"
)

// Contact is one row of the table contacts.
type Contact struct {
	ID    int64
	Name  string
	Phone sql.Null[string] // not valid if the contact has no phone
}

// ErrNotFound reports that there is no contact with the wanted ID.
var ErrNotFound = errors.New("no such contact")

// AddContact stores a new contact and returns its ID. An empty phone means
// that the contact has none, which the table stores as NULL.
func AddContact(ctx context.Context, db *sql.DB, name, phone string) (int64, error) {
	res, err := db.ExecContext(ctx, "INSERT INTO contacts (name, phone) VALUES (?, ?)", name, optional(phone))
	if err != nil {
		return 0, fmt.Errorf("add contact %q: %w", name, err)
	}

	return res.LastInsertId()
}

// SetPhone changes the phone of a contact. An empty phone removes it. If there
// is no contact with this ID, the error wraps ErrNotFound.
func SetPhone(ctx context.Context, db *sql.DB, id int64, phone string) error {
	res, err := db.ExecContext(ctx, "UPDATE contacts SET phone = ? WHERE id = ?", optional(phone), id)
	if err != nil {
		return fmt.Errorf("set phone of contact %d: %w", id, err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("set phone of contact %d: %w", id, err)
	}

	if n == 0 {
		return fmt.Errorf("set phone of contact %d: %w", id, ErrNotFound)
	}

	return nil
}

// optional returns s as a value for a column that holds NULL instead of "".
func optional(s string) sql.Null[string] {
	return sql.Null[string]{V: s, Valid: s != ""}
}

// GetContact returns the contact with the given ID.
func GetContact(ctx context.Context, db *sql.DB, id int64) (Contact, error) {
	c := Contact{ID: id}

	err := db.QueryRowContext(ctx, "SELECT name, phone FROM contacts WHERE id = ?", id).Scan(&c.Name, &c.Phone)
	if errors.Is(err, sql.ErrNoRows) {
		return Contact{}, fmt.Errorf("contact %d: %w", id, ErrNotFound)
	}

	if err != nil {
		return Contact{}, fmt.Errorf("contact %d: %w", id, err)
	}

	return c, nil
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	db, err := sql.Open("memdb", "contacts")
	if err != nil {
		return err
	}
	defer db.Close()

	// The table already holds a contact without a phone.
	for _, statement := range []string{
		"CREATE TABLE contacts (id INTEGER PRIMARY KEY, name TEXT NOT NULL, phone TEXT)",
		"INSERT INTO contacts (name, phone) VALUES ('Ann', NULL)",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	id, err := AddContact(ctx, db, "Bob", "")
	fmt.Println("AddContact returned", id, err)

	for _, id := range []int64{1, id, 99} {
		c, err := GetContact(ctx, db, id)
		fmt.Printf("GetContact(%d) = %+v, %v\n", id, c, err)
	}

	fmt.Println("SetPhone(1):", SetPhone(ctx, db, 1, "555-0100"))
	fmt.Println("SetPhone(99):", SetPhone(ctx, db, 99, "555-0199"))

	return nil
}
