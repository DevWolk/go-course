So far the course has run every program with `go run .`, which compiles the package in the current directory into a temporary binary and runs it. The go command does more than that, and the rest of this chapter covers the parts you meet in a real project:

- `go build` compiles the program and writes the binary to the current directory, named after the last element of the import path: `lesson`, or `lesson.exe` on Windows.
- `go install` writes it to `$GOBIN`, or to `bin` under `$GOPATH` (by default `~/go/bin`) when GOBIN is not set.
- Both, like `go run` and `go test`, decide first which files of the package to compile. That decision is the subject of this lesson.

## Per-OS files

A file whose name ends in `_GOOS`, `_GOARCH` or `_GOOS_GOARCH` (before `.go` and before a `_test` suffix) is compiled only for that target. `platform_windows.go` builds only when `GOOS=windows`, `dns_linux_arm64.go` only on 64-bit ARM Linux. The rule also applies to other files the go command picks up, such as `.s` assembly and `.syso` object files.

Every target needs exactly one declaration of each name. With `platform_linux.go`, `platform_darwin.go` and `platform_windows.go` alone, a FreeBSD build stops with `undefined: platformName`. If two files declare it for the same target, the build stops with `platformName redeclared in this block`. So a set of per-OS files usually ends with a fallback for everything else.

## Build constraints

The fallback cannot say "every other system" with its name. It uses a *build constraint* instead, a `//go:build` line before the package clause, followed by a blank line:

```go
//go:build !linux && !darwin && !windows

package main
```

The expression combines tags with `&&`, `||`, `!` and parentheses, and has the same meaning as in Go. During a build these tags are true: the target `GOOS` and `GOARCH`, `unix` for Unix-like systems (Linux and macOS included, Windows not), `cgo` when cgo is enabled, `go1.N` for every Go release up to the current one, and every tag you pass with `-tags`.

A tag that nothing sets is false, which gives you switches of your own. In this lesson `mode_debug.go` has `//go:build debug` and `mode_release.go` has `//go:build !debug`. A plain `go run .` compiles the release file; `go run -tags debug .` compiles the debug one instead. Several tags go into one comma-separated flag, `-tags desktop,production`. The course runs your code without flags, so here you always get the release build.

`//go:build ignore` is the conventional way to keep a file out of every build, for example a helper script that you run on its own with `go run gen.go`.

## Cross-compiling

`GOOS` and `GOARCH` choose the target, and the go command compiles for every supported target from any machine:

```
GOOS=windows GOARCH=amd64 go build .    # writes lesson.exe on Linux or macOS
GOOS=darwin GOARCH=arm64 go build .
go tool dist list                       # every supported GOOS/GOARCH pair
```

In PowerShell, set them first with `$env:GOOS = "linux"`. cgo is off by default when you cross-compile, so a program without C code needs no extra tools. `go list -f '{{.GoFiles}}' .` with the same variables shows which files a build would use.

## A file or `runtime.GOOS`?

`runtime.GOOS` and `runtime.GOARCH` tell the running program what it was built for. A `switch runtime.GOOS` is simpler than a set of files, and the standard library uses one in `os.UserConfigDir`. But every branch is compiled on every system, so each branch may call only functions that exist everywhere. Code that calls an API from one system, such as a `syscall` field that exists only on Windows or a package like `golang.org/x/sys/windows`, has to go into a file that only that system builds.

## The example

The example has one file per system and a fallback, plus the two mode files. It prints what this build was made for, then uses the `go/build` package, which applies the same selection rules as the go command, to show which files a build for other targets would compile. Edit a `//go:build` line, for example change `!debug` to `debug` in `mode_release.go`, and run again: the build breaks because no file declares `debugBuild` for a plain build. A `//go:build` line that does not parse, or one placed after the package clause, also stops the build with an error.
