Go stops [import cycles](#/packages/import-cycles), but it does not stop a package from importing something it should not. garminctl has three areas under `internal`:

- `app` wires the process and the commands;
- `containers/<feature>` holds one feature each, such as settings, apps or workouts, with its adapters for the CLI, HTTP and MCP under `ui/`;
- `ship/<package>` holds shared infrastructure: the FIT codec, device access, the Garmin Connect client, the web and MCP servers.

The layering only helps while it holds. One convenient import, say from the FIT codec into the settings feature, and the codec can no longer be changed or tested without the feature. A comment in a README does not stop that import; a test does. garminctl's `tests/architecture` lists the rules as code and fails on any import that breaks them.

## Reading imports with go/parser

`go/parser` is the parser that Go's own tools use. `parser.ImportsOnly` makes it stop after the import declarations, so it is fast and does not care what follows them:

```go
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "x.go", src, parser.ImportsOnly)
```

`f.Imports` holds an `*ast.ImportSpec` for every import, grouped or not, named or not. `spec.Path.Value` is the path as written in the source, quotes included: `"net/http"`, or `` `net/http` `` as a raw string. `strconv.Unquote` turns either into `net/http`. You need to add `go/parser`, `go/token` and `strconv` to the imports.

garminctl loads whole packages with `golang.org/x/tools/go/packages` instead, once for each build it checks (the current one, a portable Linux build, and the Linux and Windows desktop builds), because build tags and file names such as `_windows.go` decide which files, and so which imports, a build has. The idea is the same: get the imports, then judge each one.

## Rules as a function

The rules are a function from an import edge to a reason:

```go
func Violation(from, to string) string
```

An empty string means the import is allowed. Returning a reason, rather than a bool, makes the test failure explain itself: `connect -> health: a feature may import another feature only through a declared edge`.

The rules here are a smaller version of garminctl's. In order:

1. Only `cmd/...` and `internal/app/...` may import `internal/app` or anything below it.
2. Infrastructure (`internal/ship/...`) may not import a feature.
3. A feature UI may import no feature but its own. It may import anything else.
4. A feature core, any other package of a feature, may not import a UI package, and may import another feature only if `featureEdges` declares that edge. Edges are one-way and do not chain.
5. Infrastructure and feature cores may import a third-party package only if `approvedLibraries` lists it for the importing package. An import path is third-party when its first element contains a dot: `go help importpath` says the standard library reserves all paths without one.

Helpers such as `within`, `feature` and `featureUI` are given. Use `within(path, prefix)` rather than `strings.HasPrefix`: `internal/application` starts with `internal/app` but is not inside it.

## Your task

1. Write `Imports`.
2. Write `Violation`.

The tests are a table of import edges, each marked allowed or forbidden, like garminctl's. When they pass, the program checks three small files of a feature package and prints what they break.
