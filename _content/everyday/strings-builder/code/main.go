package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	columns := []string{"id", "name", "email"}
	fmt.Printf("BuildSelectQuery(%q, %q) = %q\n", "users", columns, BuildSelectQuery("users", columns))
	fmt.Printf("BuildSelectQuery(%q, nil) = %q\n", "orders", BuildSelectQuery("orders", nil))

	rows := [][]ColumnValue{
		{{Column: "title", Value: "Book"}, {Column: "price", Value: "100"}},
		{},
		{{Column: "title", Value: "Magazine"}, {Column: "price", Value: "15"}},
	}
	fmt.Printf("rows = %+v\n", rows)
	fmt.Printf("BuildBatchInserts(%q, rows) = %q\n", "products", BuildBatchInserts("products", rows))
}
