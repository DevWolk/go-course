package main

import (
	"runtime"
	"slices"
	"testing"
)

func TestBuildSelectQuery(t *testing.T) {
	tests := []struct {
		name    string
		table   string
		columns []string
		want    string
	}{
		{
			name:    "Multiple columns",
			table:   "users",
			columns: []string{"id", "name", "email"},
			want:    "SELECT id, name, email FROM users;",
		},
		{
			name:    "Single column",
			table:   "products",
			columns: []string{"price"},
			want:    "SELECT price FROM products;",
		},
		{
			name:    "Empty columns",
			table:   "orders",
			columns: []string{},
			want:    "SELECT * FROM orders;",
		},
		{
			name:    "Nil columns",
			table:   "logs",
			columns: nil,
			want:    "SELECT * FROM logs;",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildSelectQuery(tt.table, tt.columns)
			if got != tt.want {
				t.Errorf("BuildSelectQuery(%q, %v) = %q; want %q", tt.table, tt.columns, got, tt.want)
			}
		})
	}
}

func TestBuildBatchInserts(t *testing.T) {
	tests := []struct {
		name  string
		table string
		rows  [][]ColumnValue
		want  []string
	}{
		{
			name:  "Empty rows",
			table: "users",
			rows:  [][]ColumnValue{},
			want:  []string{},
		},
		{
			name:  "Empty row is skipped",
			table: "users",
			rows: [][]ColumnValue{
				{{Column: "name", Value: "Alice"}},
				{},
				{{Column: "name", Value: "Bob"}},
			},
			want: []string{
				"INSERT INTO users (name) VALUES ('Alice');",
				"INSERT INTO users (name) VALUES ('Bob');",
			},
		},
		{
			name:  "Single row with single column",
			table: "tags",
			rows: [][]ColumnValue{
				{{Column: "name", Value: "golang"}},
			},
			want: []string{
				"INSERT INTO tags (name) VALUES ('golang');",
			},
		},
		{
			name:  "Multiple rows",
			table: "users",
			rows: [][]ColumnValue{
				{{Column: "name", Value: "Alice"}},
				{{Column: "name", Value: "Bob"}},
			},
			want: []string{
				"INSERT INTO users (name) VALUES ('Alice');",
				"INSERT INTO users (name) VALUES ('Bob');",
			},
		},
		{
			name:  "Multiple columns",
			table: "products",
			rows: [][]ColumnValue{
				{
					{Column: "title", Value: "Book"},
					{Column: "price", Value: "100"},
				},
			},
			want: []string{
				"INSERT INTO products (title, price) VALUES ('Book', '100');",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildBatchInserts(tt.table, tt.rows)
			if !slices.Equal(got, tt.want) {
				t.Errorf("BuildBatchInserts(%q, %v)\ngot:  %v\nwant: %v", tt.table, tt.rows, got, tt.want)
			}
		})
	}
}

// TestLongStatements builds statements with many columns and measures the
// memory that takes. s += part copies all of s for every part, so its cost
// grows with the square of the length; a strings.Builder stays far below the
// limit.
func TestLongStatements(t *testing.T) {
	const (
		n     = 2000
		limit = 1 << 20 // bytes; the statements are 16 and 34 KB long
	)

	columns := make([]string, n)
	row := make([]ColumnValue, n)

	for i := range n {
		columns[i] = "column"
		row[i] = ColumnValue{Column: "column", Value: "value"}
	}

	const hint = "Write the parts to a strings.Builder: s += part copies the whole string every time."

	if got := allocated(func() { BuildSelectQuery("t", columns) }); got > limit {
		t.Errorf("BuildSelectQuery with %d columns allocated %d KB; want at most %d KB. %s", n, got>>10, limit>>10, hint)
	}

	if got := allocated(func() { BuildBatchInserts("t", [][]ColumnValue{row}) }); got > limit {
		t.Errorf("BuildBatchInserts with %d columns allocated %d KB; want at most %d KB. %s", n, got>>10, limit>>10, hint)
	}
}

// allocated returns how many bytes f allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)

	return after.TotalAlloc - before.TotalAlloc
}

func BenchmarkBuildSelectQuery(b *testing.B) {
	columns := []string{"id", "name", "email", "created_at", "updated_at", "status", "role"}
	for b.Loop() {
		BuildSelectQuery("users", columns)
	}
}

func BenchmarkBuildBatchInserts(b *testing.B) {
	rows := [][]ColumnValue{
		{{Column: "name", Value: "Alice"}, {Column: "email", Value: "alice@example.com"}},
		{{Column: "name", Value: "Bob"}, {Column: "email", Value: "bob@example.com"}},
		{{Column: "name", Value: "Charlie"}, {Column: "email", Value: "charlie@example.com"}},
	}
	for b.Loop() {
		BuildBatchInserts("users", rows)
	}
}
