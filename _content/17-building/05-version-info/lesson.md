A bug report is more useful when it says which build the user runs. Go gives a program two ways to know its own version.

## Build information

The go command writes build information into every binary it builds from a module, and `runtime/debug.ReadBuildInfo` returns it as a `*debug.BuildInfo`:

- `GoVersion`: the toolchain that built the binary, such as `go1.25.3`.
- `Main`: the main module, its `Path` and `Version`.
- `Deps`: every dependency module with its version.
- `Settings`: key-value pairs such as `GOOS`, `GOARCH`, `CGO_ENABLED`, `-tags` and `-ldflags` when they were given, and the `vcs.*` keys described below.

What ends up in `Main.Version` depends on how the binary was built:

| Build | `Main.Version` |
|---|---|
| `go run .`, `go test` | `(devel)` |
| `go build` in a Git checkout at tag `v1.4.0` | `v1.4.0`, or `v1.4.0+dirty` with uncommitted changes |
| `go build` one commit after the tag | a pseudo-version such as `v1.4.1-0.20261118224253-c059fb2eb077` |

`go build` in a repository also records `vcs.revision` (the commit hash), `vcs.time` and `vcs.modified` (`true` with uncommitted changes); `-buildvcs=false` turns that off. Setting `Main.Version` from the tag is new in Go 1.24. Go 1.18 to 1.23 recorded the revision but left the version at `(devel)`, which is why tools often fall back to the revision.

You can read the same information from outside: `go version -m ./tool` prints it for any Go binary.

## Setting a variable at link time

The older way, still common in release scripts, is to let the linker overwrite a string variable:

```
go build -ldflags "-X main.version=v1.4.0" .
```

`-X importpath.name=value` works on a package-level `string` variable that has no initializer or a constant one, so `var version = "dev"` works and `const version` does not. In package `main` the import path is `main`; elsewhere use the full path, such as `-X example.com/tool/internal/build.version=v1.4.0`. A misspelled name is silently ignored, so test the release binary's output. Release scripts often pass `git describe --tags`, which gives the same kind of version without depending on the Go release.

The course runs `go run .` without flags, so here `version` stays empty and `Main.Version` is `(devel)`.

## Your task

Implement `Version(linkerVersion, info)`, which returns the version a `version` command prints. It takes the first of these that applies:

1. `linkerVersion` when it is not empty: whoever built the binary chose it.
2. `info.Main.Version` when it is neither empty nor `(devel)`.
3. `devel-` and the first 12 characters of the `vcs.revision` setting, with `-dirty` appended when `vcs.modified` is `"true"`.
4. `devel`.

`info` is `nil` when there is no build information. The settings are a slice, so write a small helper that finds a value by key. `main` passes the real build information; the tests pass made-up values for each case.
