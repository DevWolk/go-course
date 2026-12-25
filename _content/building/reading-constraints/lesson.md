The go command reads the `//go:build` line of every file before it compiles anything. The parser it uses is in the standard library as the package `go/build/constraint`, which `go/build` and the buildtag check of `go vet` use too. It has three functions you need here:

```go
constraint.IsGoBuild(line)   // is this a //go:build line?
expr, err := constraint.Parse(line)
ok := expr.Eval(func(tag string) bool { ... })
```

`Parse` turns the line into an expression tree and reports a syntax error such as `unexpected end of expression`. `Eval` walks the tree and calls your function once for each tag it meets; your function says whether that tag is true for the build you have in mind. The operators work as in Go, so `!windows` is true for every tag set that does not contain `windows`.

Where the line may appear matters as much as what it says. It counts only in the file's header: before the package clause, preceded by nothing but blank lines and other comments. A `//go:build` line after the package clause is not a constraint (the compiler rejects it as a misplaced directive), and the same text inside a string literal is just text. A file may have only one such line.

The go command does two things that this exercise leaves out. It also accepts a `/* */` comment, such as a licence text, above the `//go:build` line; here only `//` comments count as part of the header. And it satisfies more tags. It sets `cgo` when cgo is enabled, `gc` or `gccgo` for the compiler, `go1.1` through the current release, and architecture levels such as `amd64.v2`. A real tool would get the full list from `go/build`, as the previous lesson did with `build.Context.MatchFile`.

## Your task

`Builds(src, t)` reports whether a build for target `t` compiles the Go file `src`, judging only by its `//go:build` line. Implement it:

1. Go through the lines of `src`, trimming spaces. Skip blank lines and `//` comments. Stop at the first other line; that is the end of the header.
2. When a header line is a `//go:build` line, parse it with `constraint.Parse`. Return an error if it does not parse, or if the header has a second one.
3. A file without a `//go:build` line builds for every target.
4. Otherwise evaluate the expression. A tag is true when it equals `t.GOOS` or `t.GOARCH`, when it is `unix` and `unixOS[t.GOOS]` is true, or when it is one of `t.Tags`.

`main` prints which of three files each target would build. Press Check to run the tests; each failing case shows the file, the target and what it expected.
