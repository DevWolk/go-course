A test compares the result with the value it expects. For numbers, strings, booleans and structs made of them, `==` and `!=` do that. Slices and maps cannot be compared this way, and neither can a struct that contains one:

```
invalid operation: a == b (slice can only be compared to nil)
invalid operation: m == n (map can only be compared to nil)
invalid operation: entry{} == entry{} (struct containing []string cannot be compared)
```

## slices.Equal and maps.Equal

`slices.Equal(got, want)` reports whether two slices have the same length and equal elements in the same order. `maps.Equal(got, want)` reports whether two maps have the same keys with equal values. Both use `==` for the elements. When those cannot be compared with `==`, `slices.EqualFunc` and `maps.EqualFunc` take a function that compares two of them. For a map of slices that function is `slices.Equal`:

```go
got := map[string][]int{"go": {1, 3}}
if !maps.EqualFunc(got, want, slices.Equal) { ... }
```

## reflect.DeepEqual

`reflect.DeepEqual(got, want)` compares any two values, including nested ones: structs field by field, pointers by what they point to. It is stricter than you may expect:

- A nil slice and an empty one are different, and so are a nil map and an empty one.
- Its parameters have type `any`, so the compiler does not check that both have the same type. `reflect.DeepEqual(1, int64(1))` compiles and is false.
- It looks at unexported fields too, so a change inside a type of another package can break your test.

Prefer `slices.Equal` and `maps.Equal` where they fit. Use `DeepEqual` for nested values for which you have no other comparison.

## Nil or empty

For `slices.Equal` and `maps.Equal`, nil and empty are the same. For most callers they are too: `len`, `range` and `append` treat them alike ([Nil slices](#/arrays-and-slices/nil-slices)). A test that insists on one of them fails when somebody rewrites the function without changing anything a caller sees. Insist only when the difference is part of what the function promises, for example because the result becomes JSON, where nil is `null` and empty is `[]`.

When such a test fails, `%v` and `%q` do not show why, since both values print as `[]`. `%#v` does:

```
got [], want []
got []string(nil), want []string{}
```

## Values with their own rules

- Two `time.Time` values for the same moment in different time zones are not `==`, and neither are they `DeepEqual`. Use `got.Equal(want)`.
- A computed `float64` is rarely equal to the number you write down: with `x, y := 0.1, 0.2`, `x+y` is `0.30000000000000004`. Check that the difference is small.
- For errors use `errors.Is` ([Sentinel errors](#/errors/sentinel-errors)).

## Print the difference

`t.Errorf("got %v, want %v", got, want)` is enough for a short slice. For a map with fifty keys the reader has to find the one that differs. Print only what differs then:

```
"go": got [1], want [1 3]
"run": missing, want [2]
"stop": got [4], want no entry
```

Many projects use the package `github.com/google/go-cmp` for this. `cmp.Diff(want, got)` returns such a description of any two values, or an empty string when they are equal. It is not part of the standard library, so here you write the comparison for one type yourself.

## Your task

Write `Diff(got, want)` for the word index that `Index` returns: a map from each word to its line numbers. It returns one line for every word whose entries differ, in the three forms above, and `""` when there is nothing to report.

- Sort the lines by word. The order of `range` over a map changes from run to run, and a failure message should not.
- Treat nil and empty the same, for the maps and for the slices in them. A word that is missing is different from a word with an empty slice.
- Print words with `%q` and slices with `%v`.

`TestIndex` in `main_test.go` shows how a test uses `Diff`.
