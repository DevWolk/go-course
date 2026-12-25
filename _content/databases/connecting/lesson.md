The package `database/sql` is Go's common way to use an SQL database. It manages connections, sends statements and turns the results into Go values. It does not know any particular database. That is the work of a *driver*, a package that implements the interfaces of `database/sql/driver` for PostgreSQL, MySQL, SQLite or another database.

## The driver

The standard library has no driver. A program adds the driver of its database as a module and imports it with `_`:

```go
import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the driver "pgx"
)
```

The program never calls the driver's package. The import runs its `init` function, which registers the driver under a name ([A registry filled by init](#/packages/registry)). The [list of drivers](https://go.dev/wiki/SQLDrivers) is in the Go wiki.

This course uses only the standard library, so the lessons of this chapter bring a driver of their own: `memdb`, in the directory `memdb`. It is a toy. It keeps its tables in the memory of the program, knows two column types and a handful of statements, and lets a test look at what arrived and make it fail. The comment at the top of `sql.go` lists the statements. Your code sees `database/sql` and not the driver, so what you learn here holds for a real database; only the SQL differs a little from one database to the next.

## Open does not connect

```go
db, err := sql.Open("memdb", "shop")
```

The first argument is the driver's name, the second the *data source name*, whose form the driver defines. For `memdb` it is the name of a database. For a database server it holds the address, the user and more, and usually a password, so read it from the environment or a file and keep it out of the code.

`Open` returns an error if no driver has that name, which usually means that the import is missing:

```
sql: unknown driver "postgres" (forgotten import?)
```

But `Open` may not connect to anything. A wrong address or password then shows up at the first statement. Call `PingContext` once at the start, so that a program that cannot reach its database says so at once.

## One *sql.DB for the program

An `*sql.DB` is not one connection. It is a pool that opens connections when it needs them and keeps some for reuse. It is safe for use by many goroutines. Open it once, when the program starts, and pass it to the code that needs it. A handler that calls `sql.Open` for every request loses the reuse and, without a `Close`, leaves connections open.

`db.Close` closes the pool. A program that uses the database until it ends rarely needs it; tests and short-lived tools do.

## Reading one row

`QueryRowContext` runs a query that should return one row, and `Scan` copies the columns into variables, in order:

```go
var name string
var price int64

err := db.QueryRowContext(ctx, "SELECT name, price FROM products WHERE id = ?", id).Scan(&name, &price)
```

The `?` is a placeholder for the value of `id`; [Queries and rows](#/databases/queries) explains why the value does not belong in the text. `QueryRowContext` returns no error of its own: whatever went wrong, `Scan` returns it.

`Scan` needs one pointer per column and converts where it can. If there are too few or too many, it fails with `sql: expected 2 destination arguments in Scan, not 1`.

When no row matches, `Scan` returns `sql.ErrNoRows`. That is often a normal answer and not a failure, so check for it first with `errors.Is` ([Sentinel errors and errors.Is](#/errors/sentinel-errors)). If several rows match, `Scan` takes the first and drops the rest without an error.

Every method that talks to the database has a form that ends in `Context`. Use that form and pass the caller's context, so that a query stops when nobody waits for its answer any more ([Context in APIs](#/context/context-in-apis)). The forms without it, such as `QueryRow`, use `context.Background()`.

Run the example. It reads one product that exists and one that does not, then shows what `Open` and `PingContext` say about a data source name the driver cannot use, and what `Open` says about a driver that was not imported.
