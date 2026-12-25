In Go, strings are immutable.
Concatenating strings with `+` in a loop causes frequent allocations and copies data multiple times.
The [`strings` package](https://pkg.go.dev/strings) provides [`Builder`](https://pkg.go.dev/strings#Builder) to minimize memory overhead by efficiently assembling strings.

## Building Strings

The zero-value of a `strings.Builder` is ready to use immediately without any explicit initialization or allocation.
You can push new data into the builder using specific write methods.
Each write method returns an error value to satisfy standard Go interfaces, but it is guaranteed to always be `nil` and is typically ignored in everyday code.

The most frequently used methods are:

- `WriteString(s string) (int, error)`: Appends a string to the buffer.
- `WriteRune(r rune) (int, error)`: Appends the UTF-8 encoding of a rune.
- `WriteByte(c byte) error`: Appends a single byte.

```go
var sb strings.Builder

sb.WriteString("Hello")
var r rune = ' '
sb.WriteRune(r)
var b byte = '.'
sb.WriteByte(b)
```

## Retrieving and Resetting

Once you have finished assembling your text, you can extract the accumulated content as a standard Go string by calling the `String()` method.
Calling `String()` is a very cheap operation because it returns the underlying byte slice as a string directly without copying the accumulated data.

If you need to reuse the same builder instance to assemble a new string (for example, inside a loop), you can call the `Reset()` method.
It empties the builder so you can build the next string. It does not keep the memory: the strings that `String()` returned share the old buffer, so the next write allocates a new one. To avoid repeated growth while building a long string, call `Grow(n)` first with an estimate of its length.

```go
var sb strings.Builder

sb.WriteString("Task One")
fmt.Println(sb.String()) // Output: Task One

// Start again with an empty builder
sb.Reset()

sb.WriteString("Task Two")
fmt.Println(sb.String()) // Output: Task Two
```

Andrew, a developer at his company, recently built a lightweight SQL query generator utility for a database migration tool.
His first naive implementation worked perfectly for small sets of data.
However, during large production migrations, the application started consuming excessive memory and struggled under heavy load.
After profiling the application, Andrew realized that standard string concatenation inside loops was forcing Go to constantly reallocate memory.
Now, he needs your help to refactor the utility using Go's `strings.Builder` to ensure the application scales well and handles large volumes of text without crushing the memory heap.

## 1. Generate SELECT Queries

Implement the `BuildSelectQuery` function with a `strings.Builder`.
It takes a table name (`string`) and a slice of column names (`[]string`).
It should return a fully formed SQL `SELECT` statement ending with a semicolon.
If the columns slice is empty or `nil`, the query should fall back to using the `*` wildcard to select all columns.

```go
columns := []string{"id", "name", "email"}
BuildSelectQuery("users", columns)
// Function return: "SELECT id, name, email FROM users;"

BuildSelectQuery("orders", nil)
// Function return: "SELECT * FROM orders;"
```

## 2. Generate Batch INSERT Statements

Implement the `BuildBatchInserts` function, also with a `strings.Builder`.
It takes a table name (`string`) and a two-dimensional slice representing database rows (`[][]ColumnValue`).
Each element in a row links a specific column name to its string value.
The function must return a slice of individual `INSERT` SQL strings.
The structured slice format guarantees a predictable and stable query output order.
If the input slice of rows is empty, return an empty string slice.
If any individual row is empty, skip it.
String values within the `VALUES` clause must be enclosed in single quotes `'`.

```go
rows := [][]ColumnValue{
    {
        {Column: "title", Value: "Book"},
        {Column: "price", Value: "100"},
    },
    {
        {Column: "title", Value: "Magazine"},
        {Column: "price", Value: "15"},
    },
}

BuildBatchInserts("products", rows)
// Function returns string slice: [
//   "INSERT INTO products (title, price) VALUES ('Book', '100');",
//   "INSERT INTO products (title, price) VALUES ('Magazine', '15');"
// ]
```

The exercise puts the values into the SQL text only because its subject is building strings.
Do not do this in a program that talks to a database: a value such as `O'Brien` ends the quoted string early and breaks the statement, and a value that an attacker chose can change what the statement does ([SQL injection](https://go.dev/doc/database/sql-injection)).
Real code, here with package `database/sql`, writes a placeholder where each value goes and passes the values separately, so the database never reads them as SQL:

```go
db.ExecContext(ctx, "INSERT INTO products (title, price) VALUES (?, ?)", "Book", "100")
```

The placeholder is `?` for MySQL and SQLite and `$1`, `$2` for PostgreSQL.
A table or column name cannot be a placeholder; choose it from a fixed list in the program. [Queries and rows](#/databases/queries) shows an injection and the fix.

## Hints

### 1. Generate SELECT Queries

- Remember that you don't need to initialize the builder with a constructor or literal.
  A simple `var sb strings.Builder` is immediately operational.
- Make sure to handle the case where the `columns` slice is empty or `nil` by appending the wildcard `*` symbol.
- Append the column names as they are, with `sb.WriteString(col)`: here they come from the program, not from a user.

### 2. Generate Batch INSERT Statements

- Use one builder per statement: declare it in the loop, or call `Reset()` at the start of each iteration; both start from an empty buffer.
- Don't forget that string values in the SQL `VALUES` clause need to be explicitly enclosed in single quotes `'`.
  You can use `WriteByte('\'')` to cleanly add them.
- Append the values as they are: no value in the tests has a quote in it.
