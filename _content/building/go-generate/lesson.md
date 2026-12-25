Some Go code is tedious to write by hand and easy to derive from something else: a table built from a data file, `String` methods for a list of constants, client code from an API description. Go's answer is to generate that code with a program and commit the result like any other source file. `go generate` is the convention for running such programs.

## //go:generate

A `//go:generate` line in a `.go` file names a command:

```go
//go:generate go run ./gen
```

`go generate ./...` finds these lines in the packages you name and runs each command in the directory of its package. It runs nothing else. `go build`, `go run` and `go test` never run generators; they compile whatever generated files are on disk. So you run `go generate` yourself after you change the input or the generator, and commit its output. People who build or install your module then need neither the generator nor its input tools.

Some details from `go help generate`:

- The line must start at the beginning of a line with `//go:generate`, without a space after `//`.
- The command runs directly, not through a shell, so pipes and globs do not work. The go command expands `$GOFILE`, `$GOPACKAGE`, `$GOOS`, `$GOARCH` and other environment variables in it.
- `go generate` does not parse the file, so the same text inside a comment block or a raw string also counts as a directive.
- `-n` prints the commands without running them, `-x` prints them as they run, `-run regexp` picks some of them.

The command is often `go run` on a generator in the same module, as here, or a tool such as `stringer` declared with a `tool` line in `go.mod` and run as `go tool stringer -type=Color`.

## Marking generated code

A generated file should start with a comment that matches this regular expression, before the package clause:

```
^// Code generated .* DO NOT EDIT\.$
```

It tells a reader not to fix the file by hand, and tools look for it: `ast.IsGenerated` in `go/ast` checks for the line, and linters can be told to skip such files. Fix a problem in the generator or in its input, then generate again.

## The example

`gen/main.go` reads `colors.txt` and writes `colors_gen.go`: a map from color names to RGB values. It builds the source as text without caring about layout and passes it through `format.Source`, which aligns the map and fails if the generator produced invalid Go. `main.go` holds the `//go:generate` line and prints the map.

Run prints the colors from the `colors_gen.go` that is already there. The course cannot run `go generate`, but you can. In the course's checkout, this prints the lesson's directory:

```
make gocourse ARGS="path building/go-generate"
```

Add a line such as `danger #d32f2f` to `colors.txt` there. Then open a shell in the build container with `make bash`, go to the same directory and run the generator:

```
cd .cache/workspace/lessons/building/go-generate
go generate -x .
go run .
```

If you run the course without Docker, use `gocourse path building/go-generate` and your own terminal.

`go generate -x` prints `go run ./gen` as it runs it, and the new color appears in `colors_gen.go` and in the output. The course restores `colors.txt` and `gen/` to the lesson's version whenever it runs the lesson, so experiment with them in the terminal; Reset restores `colors_gen.go`.

If the output of a generator depends only on its input, generating twice gives the same file, and CI can check that by running `go generate ./...` and then `git diff --exit-code`.
