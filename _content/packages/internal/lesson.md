Exported names are visible to every package that imports yours. Sometimes a package should be shared by a few packages of one project but not by anyone else. A directory named `internal` does that.

**The rule:** a package whose import path contains an `internal` element can be imported only by packages in the directory tree rooted at the parent of `internal`.

In this example the parent of `shop/internal/pricing` is `shop`, so:

| Importer | May import `lesson/shop/internal/pricing`? |
| --- | --- |
| `lesson/shop` | yes: it is the parent |
| `lesson/shop/cart` | yes: it is inside `shop/` |
| `lesson` (this `main`) | no: it is outside `shop/` |
| a package in another module | no |

The go command checks this before it compiles anything. This example does not build, on purpose:

```
package lesson
	main.go:7:2: use of internal package lesson/shop/internal/pricing not allowed
```

Delete the `pricing` import and the line that uses it, and the program runs: `main` still gets taxed prices through `shop`, which is allowed to use `pricing`.

The rule works the same across modules. If module `example.com/lib` has a package `example.com/lib/internal/x`, a program in another module that imports it gets `use of internal package example.com/lib/internal/x not allowed`, even though it can import `example.com/lib` itself. The standard library has many internal packages, such as `internal/cpu`; your code cannot import them for the same reason.

## Why use it

Anything another module imports becomes something you have to keep working. An `internal` package is free to change: its importers all live in your own module, and you can update them in the same commit. Exported names in an `internal` package are exported only to the packages allowed to import it.

A common layout for a program puts its commands in `cmd/` and all other packages under `internal/` at the module root. Every package in the module can then import every internal package, and no other module can import any of them. A library keeps its public packages outside `internal/` and its helpers inside.
