A transfer between two accounts takes two statements. If the program stops or the database fails between them, the money has left one account and not reached the other. A *transaction* joins statements: either all of them take effect, or none does.

## Begin, commit, roll back

```go
tx, err := db.BeginTx(ctx, nil)
if err != nil {
	return err
}
defer tx.Rollback()

if _, err := tx.ExecContext(ctx, "UPDATE ..."); err != nil {
	return err
}
if _, err := tx.ExecContext(ctx, "UPDATE ..."); err != nil {
	return err
}

return tx.Commit()
```

`BeginTx` starts the transaction, `Commit` makes its changes permanent, and `Rollback` drops them.

**Put `defer tx.Rollback()` right after the error check of `BeginTx`.** Every `return` before `Commit` then undoes the changes, also the one that somebody adds next year. After a successful `Commit`, `Rollback` does nothing and returns `sql.ErrTxDone`, which the `defer` ignores. Without a rollback, the transaction stays open until its context ends. Until then it keeps its connection, and in most databases also its locks, so that other transactions wait for it.

**Return the error of `Commit`.** The database can refuse at this point, for example because of another transaction or a lost connection. Then nothing was changed, and a function that returns `nil` tells its caller that the money has moved.

**Call the methods of `tx`, not those of `db`.** `db.ExecContext` takes another connection from the pool. The statement runs outside the transaction: it does not see the transaction's changes, and a rollback does not undo it. The compiler cannot tell, because both have the same methods. A helper function that takes a `*sql.Tx` cannot get this wrong.

The context of `BeginTx` covers the whole transaction. When it ends before `Commit`, `database/sql` rolls the transaction back, and `Commit` returns an error.

## Two transactions at the same time

A transaction does not by itself stop others from reading what it has read. This one reads a balance and then writes:

```go
err := tx.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", from).Scan(&balance)
// if balance >= amount, subtract it
```

In the default mode of many databases, two such transactions can read the same balance, and both find that there is enough money. Put the condition into the statement that writes, as the exercise does, and look at `RowsAffected`:

```sql
UPDATE accounts SET balance = balance - ? WHERE id = ? AND balance >= ?
```

Or ask for a stricter mode with `&sql.TxOptions{Isolation: sql.LevelSerializable}` as the second argument of `BeginTx`. The database then refuses one of the two transactions with an error, and the program has to run it again from the start. `memdb` has only one mode, in which `Commit` fails if anything has changed since the transaction began. It refuses any other with `sql: driver does not support non-default isolation level`, so pass `nil` in the exercise.

Keep transactions short. Don't call another service or wait for a user while one is open.

## Limits of the pool

Every open transaction and every open `*sql.Rows` occupies one connection. By default the pool opens as many connections as the program asks for and keeps two of them when they are idle. A database server accepts only a limited number, for all its clients together. Set the limits once, after `Open`:

```go
db.SetMaxOpenConns(20)                  // the next statement waits for a free one
db.SetMaxIdleConns(20)                  // keep them for reuse
db.SetConnMaxIdleTime(5 * time.Minute)  // but close those that nobody uses
db.SetConnMaxLifetime(30 * time.Minute) // and replace old ones
```

The numbers depend on your server and on how many copies of your program use it. `db.Stats()` returns how many connections are in use and how often and how long statements had to wait for one.

With a limit, a mistake from above becomes a program that hangs. Here the transaction holds the only connection, and the query on `db` waits for a second one:

```go
db.SetMaxOpenConns(1)

tx, err := db.BeginTx(ctx, nil)
// ...
err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM accounts").Scan(&n)
```

If `ctx` has a deadline, the query returns `context deadline exceeded` when it is reached. Without a deadline it waits forever. So give every request a deadline ([Timeouts, deadlines and causes](#/context/deadlines)), and never use `db` while the same goroutine holds a transaction or open rows.

## Your task

Run the program. The second transfer goes to an account that does not exist. It returns an error, and 300 cents are gone.

Make `Transfer` run its statements in one transaction, so that no balance changes when it returns an error. The tests make every statement fail in turn, `BEGIN` and `COMMIT` included, and ask `memdb` whether a transaction was left open.
