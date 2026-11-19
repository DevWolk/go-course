Go has one source format, and a program produces it: `gofmt`. It indents with tabs, aligns with spaces, puts braces and blank lines where the format says, and sorts imports within each group. It has no settings, so all Go code looks the same, diffs show only real changes, and nobody argues about style in code review. It does not wrap long lines; Go has no line length limit.

```
gofmt -l .     # list files whose formatting differs
gofmt -d .     # show the differences as a diff
gofmt -w .     # rewrite the files
gofmt -s -w .  # also simplify, e.g. []T{T{1}} becomes []T{{1}}
go fmt ./...   # runs gofmt -l -w on the packages
```

Editors with Go support usually format on save. CI often runs `gofmt -l` and fails when it prints anything. Stricter formatters such as `gofumpt` start with gofmt's rules and add their own; `goimports` also adds and removes import lines.

## Formatting from a program

The formatter is a standard library package, `go/format`, so a program can format code too:

```go
out, err := format.Source(src) // src and out are []byte
```

`format.Source` takes a whole file, or a list of declarations or statements, and returns it in gofmt style. For a whole file it also sorts the imports. It does not apply the `-s` simplifications. When the source does not parse, it returns a syntax error with a line and column, such as `3:15: expected '}', found 'EOF'`.

The usual users are programs that write Go code: a code generator builds the source as text, then passes it through `format.Source` so the result looks hand-written, and the syntax check catches a bug in the generator before anyone compiles its output. The next lesson does exactly that.

## Your task

1. `Format(name, src)`: return `src` formatted with `format.Source`. When it fails, return an error that starts with the file name and wraps the syntax error, like `broken.go: 3:15: expected '}', found 'EOF'`.
2. `Unformatted(files)`: work like `gofmt -l` on a map from file names to sources. Return the names of the files whose formatted text differs from the original, sorted. A file that does not parse goes into the error instead; keep checking the other files and return all such errors joined with `errors.Join`.

Visiting a map gives a different order on every run. Visit the names in sorted order (`slices.Sorted(maps.Keys(files))`), so the result and the joined error are the same every time.
