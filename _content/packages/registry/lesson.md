The most common job for `init` is filling a *registry*: a package-level map that other code adds entries to at start-up. The standard library does this in two places you saw in the previous lesson:

- `database/sql` keeps a map of drivers. A driver package calls `sql.Register("postgres", d)` from its `init`, and the program imports the driver with `_` ([Connecting to a database](#/databases/connecting)).
- `image` keeps a list of formats that `image/png`, `image/jpeg` and `image/gif` add to from their `init` functions.

Two rules from the previous lesson make this work. Package-level variables get their values before any `init` runs, so a map declared with `= map[string]T{}` exists by the time the first `init` calls `Register`. If you declare it as `var m map[string]T` instead, it is `nil`, and the first `Register` panics with `assignment to entry in nil map`, before `main` even starts.

The order of the `init` calls is fixed but depends on file names, and the order of a range over a map can change from one run to the next. Anything the registry hands out in order, such as a list of names, should be sorted, so the output does not change when someone renames a file or adds an entry.

`sql.Register` panics when the name is already taken or the driver is `nil`. Panicking is right here: the arguments are written in the program's source, the call runs at start-up, and a duplicate means two packages claim the same name, which only a programmer can fix.

## The cost of registries

A registry is global state. Every test in the package shares it, and a test that registers something changes it for the tests that run after it. Which entries exist depends on which packages happen to be imported anywhere in the program, which is hard to see when reading `main`. For code inside one program, an explicit list is often clearer: `main` builds the slice or map of what it needs and passes it on. Use `init` registration when the package that owns the registry cannot know its entries in advance, as with database drivers that live in other modules.

## Your task

The program converts between units through a registry in `registry.go`. Each converter is defined in its own file: `length.go` and `temperature.go`.

1. In `registry.go`, implement `Register`, `Lookup` and `Names`. `Register` panics on an empty name, a `nil` converter or a name that is already registered, and in those cases it stores nothing. `Names` returns a new, sorted slice each time.
2. In `length.go` and `temperature.go`, add an `init` function that registers that file's converters under the names given in the TODO comments.

Collect the keys into a slice and sort it with `slices.Sort`, as the method `names` does in [A package is a directory](#/packages/packages).
