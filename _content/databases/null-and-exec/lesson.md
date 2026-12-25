Statements that change data return no rows. Run them with `ExecContext`:

```go
res, err := db.ExecContext(ctx, "UPDATE contacts SET phone = ? WHERE id = ?", phone, id)
```

Don't use `QueryContext` for them: it returns `*sql.Rows`, and if you ignore them, they stay open and keep a connection.

## What a statement did

The `sql.Result` answers two questions:

- `RowsAffected()` returns how many rows the statement inserted, changed or deleted. An `UPDATE` or `DELETE` whose `WHERE` matches nothing is not an error for the database. If the row should have been there, `RowsAffected` is how you find out: 0 means that it was not.
- `LastInsertId()` returns the ID that the database gave to a new row.

Both return an error too, because not every database supports them. PostgreSQL has no `LastInsertId`: there you write `INSERT ... RETURNING id` and read the ID with `QueryRowContext`. MySQL's driver counts only the rows whose values are different after an `UPDATE`, unless you set its option `clientFoundRows`, so writing the value that is already there gives 0.

## NULL is not a zero value

A column that is not declared `NOT NULL` can hold `NULL`: there is no value. A Go `string` or `int64` has no such state, and `Scan` refuses to invent one:

```
sql: Scan error on column index 1, name "phone": converting NULL to string is unsupported
```

The error appears only when a row with `NULL` arrives, which may be long after the code was written. Look at the table's definition when you write the query.

`sql.Null[T]` holds a value that may be missing:

```go
type Null[T any] struct {
	V     T
	Valid bool // false for NULL
}
```

It works in both directions. As a destination of `Scan`, it gets `Valid: false` for `NULL`. As an argument, it is sent as `NULL` when `Valid` is false:

```go
var phone sql.Null[string]
err := row.Scan(&phone)
if phone.Valid {
	call(phone.V)
}

db.ExecContext(ctx, "UPDATE contacts SET phone = ? WHERE id = ?", sql.Null[string]{}, id) // stores NULL
```

Code from before Go 1.22 uses one type per kind of value: `sql.NullString`, `sql.NullInt64`, `sql.NullTime` and others. They work the same way.

A pointer works too: `Scan` sets a `*string` to `nil` for `NULL`, and a `nil` pointer as an argument is `NULL`. A pointer is handy in a struct that also becomes JSON, because `nil` is encoded as `null`, while `sql.Null` is encoded with its fields, as `{"V":"","Valid":false}`.

If `NULL` and the empty string mean the same to your program, declare the column `NOT NULL` with the default `''` and there is nothing to handle. If both can occur, decide which one means "no value" and store only that one, as this exercise does.

In SQL, comparing with `NULL` gives `NULL`, which is not true. So `WHERE phone = ?` with a `NULL` argument matches no row, not even those without a phone. Write `WHERE phone IS NULL`.

## Your task

The table `contacts` has a column `phone` that may be `NULL`. Fix the three functions:

1. `GetContact` fails for a contact without a phone. Return such a contact with a `Phone` that is not valid.
2. `AddContact` and `SetPhone` store an empty phone as `''`. Store `NULL`.
3. `SetPhone` returns no error for a contact that does not exist. Return one that wraps `ErrNotFound`.
