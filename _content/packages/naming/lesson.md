Every use of an exported name is qualified by the package name: `stock.New`, `http.Get`, `strings.Cut`. The package name is part of every call, so choose it with the names inside it in mind.

## Package names

Make it short, lower case and one word: `stock`, `pricing`, `paths`. No underscores and no `mixedCaps`. The name should say what the package provides, so that a call reads well: `paths.Cache()` returns a cache directory, `pricing.WithVAT(p)` adds tax.

Avoid names that describe nothing, such as `util`, `common`, `helpers`, `misc`, `base` or `types`. `util.FormatPrice(p)` tells the reader nothing that `FormatPrice` did not, and a package with such a name collects unrelated code because anything fits. It is then imported almost everywhere, and every importer depends on all of it. Split it by purpose instead: `money.Format(p)`.

Avoid names that clash with packages the same files are likely to import, or with good local variable names. If a package of helpers for `net/http` were called `http`, every file that uses both would have to rename one import. A name such as `httpx` avoids that.

## Names inside a package

The package name already says what area the code is in, so do not repeat it in the names inside. This repetition is called *stutter*:

| Stutters | Reads well |
| --- | --- |
| `stock.StockInventory` | `stock.Inventory` |
| `http.HTTPServer` | `http.Server` |
| `pricing.PriceWithVAT` | `pricing.WithVAT` |
| `stock.NewInventory()` when `Inventory` is the package's only type | `stock.New()` |

A constructor is usually `New` when the package has one main type (`list.New` returns a `*list.List`), and `NewX` when it has several (`bufio.NewReader`, `bufio.NewWriter`). A type named after its package, such as `time.Time` or `list.List`, is fine when it is what the package is about.

## Package documentation

A *package comment*, which [Weather Forecast](#/basics/weather-forecast) introduced, is a comment right before the package clause that starts with `Package` and the name:

```go
// Package stock counts the items in a warehouse.
package stock
```

Write it in one file of the package. A package with a long comment often keeps it in a file of its own, `doc.go`, that holds nothing else. For a command, the comment describes the program and starts with its name, for example `// Gofmt formats Go programs.`

`go doc` and pkg.go.dev build the documentation from these comments and from the comments on exported names. They leave unexported names out: `go doc -all` on the `stock` package of [A package is a directory](#/packages/packages) shows `Inventory`, `New`, `Add`, `Count` and `Report`, prints `// Has unexported fields.` inside `Inventory`, and does not mention `counts` or `names`. Reading the output of `go doc` on your own package is a quick check of its API: is everything there something a caller needs, and does each name make sense after the package name?
