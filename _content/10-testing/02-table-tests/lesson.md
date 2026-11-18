Most tests check one function with many inputs. Instead of repeating the same `if` for each input, put the inputs and expected results in a table, a slice of structs, and loop over it:

```go
tests := []struct {
	name string
	in   string
	want string
}{
	{name: "empty", in: "", want: ""},
	{name: "ASCII", in: "abcd", want: "dcba"},
	{name: "non-ASCII", in: "héllo", want: "olléh"},
}

for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		if got := Reverse(tt.in); got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.in, got, tt.want)
		}
	})
}
```

A new case is one more line in the table. Use a table when every case is checked the same way. When some cases need different checks, for example error cases, write a second test function with its own table, not a table full of flags and `if`s.

## Subtests

`t.Run(name, f)` runs `f` as a subtest with its own `t`. The subtest is reported under the name `TestReverse/non-ASCII`, so the output says which case failed. `t.Fatal` inside a subtest ends only that subtest; the loop goes on with the next row.

Give each row a short name that says what it checks. `go test` replaces spaces in names with underscores, and adds `#01`, `#02` to repeated names, so keep names unique. The name is also how you run a single case:

```sh
go test -run 'TestReverse/non-ASCII' -v
```

`-run` splits its pattern at slashes and matches each part against one level of test names.

A subtest that calls `t.Parallel()` runs at the same time as the other parallel subtests of its parent. Since Go 1.22, each loop iteration has its own `tt`, so the closure can use it safely; older code copies it first with `tt := tt`.

## Your task

`Abbrev(s, limit)` in `main.go` is correct. Your job is its test table, `abbrevTests`. `TestAbbrev` in `main_test.go` runs each row as a subtest.

The table has one row. `checker_test.go` runs it against four broken versions of `Abbrev`, and only one of them fails a row. Add rows until every broken version fails at least one. The checker also compares each row with a correct `Abbrev`, so a row with a wrong `want` fails too.

Think about the edges: a string shorter than `limit`, exactly `limit` characters long, and longer. Then think about text that is not ASCII.
