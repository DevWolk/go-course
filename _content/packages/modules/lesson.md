A *module* is a tree of packages that is versioned and released together. Its root directory holds a `go.mod` file. Every lesson in this course is a module with this `go.mod`:

```
module lesson

go 1.27
```

The course cannot run the commands below, because it only runs `go run .` and `go test`. Try them in a project on your own machine.

## go.mod

**`module`** names the module. Import paths of its packages start with this path: `lesson/stock`. A module that others will download has a path where the go command can find it, usually the repository URL, such as `github.com/you/project`. A module nobody imports, like these lessons, can use any name.

**`go`** sets the minimum Go version for the module and the language version of its code. Since Go 1.21 it is a requirement, not a hint: an older toolchain refuses the module, or by default downloads a newer one. The compiler also rejects language features added after that version. In a module that says `go 1.25`, this Go 1.26 feature fails to build:

```
./main.go:10:7: new(42) requires go1.26 or later (-lang was set to go1.25; check go.mod)
```

Library functions newer than the `go` line are reported by `go vet` and by `go test`, which runs part of vet: `errors.AsType requires go1.26 or later (module is go1.25)`.

**`require`** lists other modules and the minimum version of each:

```
require (
	github.com/wailsapp/wails/v3 v3.1.0
	golang.org/x/net v0.62.0
)

require golang.org/x/sync v0.24.0 // indirect
```

`// indirect` marks a module that no package of this module imports directly; one of your dependencies needs it. `go mod tidy` keeps the direct requirements in one block and the indirect ones in a second.

**`toolchain`** names a Go version to use when the installed one is older, such as `toolchain go1.27.5`. The go command then downloads it, unless `GOTOOLCHAIN=local` is set. It is a suggestion for people who work on this module, while the `go` line is a minimum for everyone who uses it: modules that depend on yours ignore the `toolchain` line.

**`tool`** (Go 1.24) names a command that the project runs but does not import:

```
tool golang.org/x/tools/cmd/stringer
```

`go get -tool golang.org/x/tools/cmd/stringer` adds this line and the `require` lines with the versions. `go tool stringer` then builds and runs that version, so everyone on the project uses the same one. [Generating code with go generate](#/building/go-generate) shows a common use.

Other directives are rarer: `replace` swaps a module for another version or a local directory (for work on several modules at once, see [Workspaces and private modules](#/packages/workspaces)), `exclude` skips a version, and `retract` marks versions of your own module that should not be used.

## Versions

Versions follow semantic versioning: `vMAJOR.MINOR.PATCH`. A new minor or patch version must stay compatible with older ones of the same major version. `v0` versions promise nothing.

When several modules require different versions of the same dependency, Go uses *minimal version selection*: it takes the highest of the minimum versions that anyone asked for, and never a newer one just because it exists. The result, the *build list*, follows from the `go.mod` files alone, so builds are repeatable without a separate lock file.

A new major version is incompatible by definition, so from `v2` on it gets a new module path with a *major version suffix*: `github.com/wailsapp/wails/v3`. Its packages are imported with the suffix, `github.com/wailsapp/wails/v3/pkg/application`, but the package name stays `application`. The suffix lets one program use `v1` and `v2` of a module side by side. The standard library uses the same naming: `math/rand/v2` is package `rand`.

## go.sum

`go.sum` holds a cryptographic hash for each module version the build needs, usually two lines: one for the module's files and one for its `go.mod` alone. When the go command downloads a module, it checks the hash against `go.sum`, and for a version not yet in `go.sum`, against the public checksum database `sum.golang.org`. A dependency that was changed after its release then fails to build instead of slipping in. Commit `go.sum` together with `go.mod`. A module with no dependencies, like these lessons, has no `go.sum`.

## Commands for dependencies

- `go mod init example.com/project` creates `go.mod` in the current directory, with the `module` line and a `go` line.
- `go get example.com/pkg@v1.4.0` adds a requirement or changes its version; `@latest` picks the newest release, and `@none` removes the module. `go get -u ./...` upgrades the dependencies of all your packages.
- `go mod tidy` makes `go.mod` and `go.sum` match the code: it adds modules that your imports need and removes the ones nothing uses. Run it after adding or deleting imports.
- `go list -m all` prints the build list: your module and the selected version of every dependency. `go list -m -u all` also shows available upgrades.
- `go mod why -m example.com/pkg` shows which of your packages pulls a module in.

## The go command

- `go run .` builds the package in the current directory and runs it. This is what Run does in the course.
- `go build` compiles. For a `main` package it writes an executable; for other packages it only checks that they build.
- `go test ./...` runs the tests of every package below the current directory. `./...` matches all packages in the tree; it works with `build` and `vet` too.
- `go vet` looks for likely mistakes the compiler accepts, such as a `Printf` format that does not match its arguments.
- `go doc strings.Cut` prints the documentation of a package or one of its names, built from doc comments; `go doc -all ./stock` prints a whole package.
- `gofmt -l .` lists files that are not formatted the standard way; `go fmt ./...` rewrites them.
- `go install example.com/cmd/tool@v1.2.0` builds a command at a version and puts it in `$GOBIN`, or `$HOME/go/bin` by default.
