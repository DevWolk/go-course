[Modules and the go command](#/packages/modules) covered one module with public dependencies. This lesson covers the cases around it: several modules that you change together, dependencies that are not public, and checks on the dependencies you have. As there, the course cannot run these commands; try them in a project of your own.

## Workspaces

Suppose the module `example.com/app` uses the module `example.com/greet`, both are checked out next to each other, and you want to change both. The app still builds with the released version of `greet`, not with your copy. A *workspace* changes that:

```
go work init ./app ./greet
```

This writes a file `go.work` in the current directory:

```
go 1.27.5

use (
	./app
	./greet
)
```

In this directory and below it, the go command now takes both modules from disk, whatever version `app/go.mod` asks for. `go work use ./other` adds a module. `go test work` tests the packages of all modules in the workspace; `./...` in a directory without a `go.mod` does not.

A workspace is a setup of one developer, so `go.work` is usually not committed. Before you release a module, check in its directory that it also builds without the workspace, against the versions in its own `go.mod`:

```
GOWORK=off go build ./...
```

If `app` needs something new from `greet`, this fails until `greet` has a new version and `app` requires it.

Older projects use a `replace` line in `go.mod` for the same purpose: `replace example.com/greet => ../greet`. It works for one module, but it is part of a file that you commit, and it breaks the build for everyone who does not have `../greet`.

## Where modules come from

By default the go command downloads modules from a proxy run by Google and checks their hashes in a public database:

| Variable | Default | Meaning |
| --- | --- | --- |
| `GOPROXY` | `https://proxy.golang.org,direct` | where to ask for a module, in order; `direct` means its own repository, `off` means no downloads |
| `GOSUMDB` | `sum.golang.org` | the checksum database |
| `GOPRIVATE` | empty | modules for which neither is used |

The proxy and the database cannot see a private repository, so the hash of a private module cannot be checked there:

```
go: example.com/greet@v1.0.0: verifying module: ... reading https://sum.golang.org/lookup/example.com/greet@v1.0.0: 404 Not Found
```

Both servers also learn the path of every module you ask for. Set `GOPRIVATE` to the paths of your private modules, separated by commas:

```
go env -w GOPRIVATE=github.com/acme,git.acme.dev
```

`github.com/acme` covers every module below it, and `*` works as in file names. `go env -w` saves the setting for your user; in CI, set the environment variable. The go command then goes to the repository directly and does not ask the database. `go.sum` still records the hash and later downloads are checked against it.

Access to the repository is up to git. When git has no credentials, `go get` fails with `could not read Username for 'https://github.com': terminal prompts disabled`. The Go FAQ, linked below, shows how to set up a token or SSH.

A company can also run its own proxy that holds both public and private modules, and set `GOPROXY` to its address.

## Vendoring

`go mod vendor` copies the packages that your build needs into the directory `vendor`, and lists them in `vendor/modules.txt`. When `vendor` exists, `go build` and `go test` use it and download nothing. Projects commit it to build without a network, or to see changes in dependencies during review. Most projects do without it.

Do not edit files in `vendor`, and run `go mod vendor` after every change to `go.mod`. If you forget, the build stops:

```
go: inconsistent vendoring in .../app:
	golang.org/x/text@v0.44.0: is explicitly required in go.mod, but not marked as explicit in vendor/modules.txt
```

## Checking dependencies

`go mod verify` compares the downloaded modules in your module cache with the hashes that were recorded when they were downloaded. It prints `all modules verified`, or the modules that changed: `golang.org/x/text v0.44.0: dir has been modified`. A normal build does not repeat this check. The command says nothing about whether a dependency is safe, only that it is the code that was downloaded.

`govulncheck` looks for known vulnerabilities. Add it as a tool and run it:

```
go get -tool golang.org/x/vuln/cmd/govulncheck
go tool govulncheck ./...
```

It reports a vulnerability when your code can reach the affected function, not just because the module is in `go.mod`:

```
Vulnerability #1: GO-2022-1059
    Denial of service via crafted Accept-Language header in
    golang.org/x/text/language
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.7
    Fixed in: golang.org/x/text@v0.3.8
    Example traces found:
      #1: main.go:10:45: app.main calls language.ParseAcceptLanguage
```

The fix is `go get golang.org/x/text@latest`, or at least the version after `Fixed in`. For a vulnerability in the standard library, update Go. The exit status is 3 when something was found, so a CI job fails. Run it there on a schedule as well as on each change: new vulnerabilities are found in code that did not change.
