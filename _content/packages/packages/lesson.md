So far you have written every program as one package, `main`; a few exercises imported a ready-made helper package such as `lesson/pic`. Real programs split their code into several packages. This chapter covers how packages are laid out, what one package can see of another, how packages are initialized, and how modules tie packages to versions.

## A package is a directory

A package is the set of `.go` files in one directory. Every file starts with the same package clause:

```go
package stock
```

Two files in one directory with different package names do not build; the go command reports `found packages stock (report.go) and other (x.go)`. The one exception is a test file: `stock_test.go` may say `package stock_test` to test the package from the outside.

The files of a package share one namespace. In the example, `report.go` calls `inv.names()`, which `stock.go` declares, without importing anything. Imports are different: each file lists the packages it uses. `report.go` imports `fmt` and `strings` for itself; if `stock.go` used `fmt` without importing it, the build would fail with `undefined: fmt`.

## Import paths and package names

The example is a module named `lesson` ([Modules and the go command](#/packages/modules) explains modules). A package's *import path* is the module path followed by the package's directory, so the directory `stock` has the import path `lesson/stock`. Standard library packages have short paths such as `fmt` or `net/http`.

The import path says where the package is. The *package name*, from the package clause, is the identifier you write in front of the dot: `stock.New`. By convention the name is the last element of the path, as [Packages](#/basics/packages) showed: `net/http` is package `http`. When two imports have the same name, as `math/rand` and `crypto/rand` (both are package `rand`), give one of them another name in the import:

```go
import (
	"math/rand"
	crand "crypto/rand"
)
```

## Exported and unexported names

[Exported names](#/basics/exported-names) gave the rule: a package-level name that starts with an upper-case letter, such as `Inventory`, `New` or `Add`, is *exported*, and other packages can use only those. Any other name, including one that starts with `_`, is *unexported*: every file of the package can use it, and no other package can. Go has no `public`, `private` or `protected` keywords; the first letter of the name decides.

The rule applies to struct fields and methods too. `Inventory` is exported but its field `counts` is not, and neither is the method `names`. Uncommenting the lines at the end of `main` gives:

```
./main.go:20:18: inv.counts undefined (cannot refer to unexported field counts)
./main.go:21:18: inv.names undefined (cannot refer to unexported method names)
./main.go:22:25: cannot refer to unexported field counts in struct literal of type stock.Inventory
```

So `main` can create an inventory only with `stock.New`, and can change the counts only with `Add`. Package `stock` decides what the counts may hold, and it can change how it stores them without breaking any caller. The exported names are the package's API; the rest is how it works inside.

Run the example, then uncomment one line at a time to see each error.
