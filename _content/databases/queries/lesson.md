A query that returns any number of rows goes through `QueryContext`. It returns `*sql.Rows`, which reads the rows one by one:

```go
rows, err := db.QueryContext(ctx, "SELECT id, total FROM orders WHERE customer = ?", customer)
if err != nil {
	return nil, err
}
defer rows.Close()

for rows.Next() {
	var o Order
	if err := rows.Scan(&o.ID, &o.Total); err != nil {
		return nil, err
	}
	orders = append(orders, o)
}

if err := rows.Err(); err != nil {
	return nil, err
}
```

`Next` moves to the next row and reports whether there is one. `Scan` copies the columns of that row. Two lines of this pattern are easy to leave out, because the program seems to work without them.

## Close the rows

An open `*sql.Rows` holds a connection of the pool. When `Next` returns false, the rows close themselves and give the connection back. A `return` or `break` inside the loop, such as the one after the failed `Scan` above, leaves them open. The connection then comes back only when the query's context ends, and with a context that never ends the program has lost it. A pool without a limit opens another one, until the database server refuses. In a pool with a limit, the next query waits.

Write `defer rows.Close()` right after the error check of the query. Closing twice does no harm.

## Check rows.Err

`Next` returns false in two cases: there are no more rows, or reading failed, because the connection broke or the context ended. After the loop the two look the same. `rows.Err()` tells them apart: it returns `nil` at the real end. Without this check, a function returns half of the rows as if they were all.

## Never put a value into the SQL text

This line builds the statement from strings:

```go
query := "SELECT id, total FROM orders WHERE customer = '" + customer + "'"
```

It works for `Ann`. For `O'Brien` the quote in the name ends the SQL text early, and the statement is invalid. And whoever chooses the name can choose the statement. The name `nobody' OR '1'='1` gives

```sql
SELECT id, total FROM orders WHERE customer = 'nobody' OR '1'='1'
```

The condition is true for every row, so the query returns the orders of all customers. This is *SQL injection*. With other input it can read other tables or change data.

Put a *placeholder* where the value belongs, and pass the value as an argument:

```go
db.QueryContext(ctx, "SELECT id, total FROM orders WHERE customer = ?", customer)
```

The value is never read as SQL, whatever characters it holds. `fmt.Sprintf` is no better than `+`, and escaping quotes yourself is a rule you have to remember at every call.

The form of a placeholder depends on the driver: `?` for MySQL and SQLite, `$1`, `$2` for PostgreSQL. A placeholder stands for a value only. It cannot stand for a table, a column or `ORDER BY ... DESC`. If the caller chooses one of those, compare the choice with a fixed list and use your own text:

```go
order := "id"
if sortBy == "total" {
	order = "total"
}
```

## No row

`QueryRowContext` with a `Scan` that returns `sql.ErrNoRows` was in [Connecting to a database](#/databases/connecting). Code that calls your function should not have to know that an SQL database is behind it. Turn `sql.ErrNoRows` into an error of your own package, and only that one: a broken connection does not mean that the order does not exist.

## Your task

`OrdersFor` and `FindOrder` work while nothing goes wrong. Run the program and look at the second line, which shows the orders of everybody. Then fix them:

1. Pass `customer` to the query as an argument.
2. Use the methods that take a context.
3. Close the rows on every path.
4. Return the error that `rows.Err` reports.
5. Return an error that wraps `ErrNotFound` when there is no order with the ID. Wrap any other error unchanged.

The tests ask `memdb` how many results are still open and which statements it received, and make it fail in the middle of a result.
