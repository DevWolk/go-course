`io.Reader` hides where bytes come from. The `io/fs` package does the same for a whole tree of files: `fs.FS` is an interface with a single method,

```go
type FS interface {
	Open(name string) (fs.File, error)
}
```

and several types implement it:

- `os.DirFS("dir")`: a directory on disk;
- `embed.FS`: files compiled into the program;
- `fstest.MapFS`: files in a map, for tests;
- `*zip.Reader`: the contents of a ZIP archive;
- `(*os.Root).FS()`: a directory with access confined to it (next lesson).

A function that takes an `fs.FS` works with all of them. In tests you hand it a `MapFS` instead of creating files on disk.

Names in an `fs.FS` are always slash-separated and relative, such as `docs/guide.md`, on Windows too. They must not start with `/` or contain `..`, and `"."` names the root. `fs.ValidPath` checks a name.

Helper functions build on `Open`: `fs.ReadFile`, `fs.ReadDir`, `fs.Stat`, `fs.Glob`, and `fs.Sub(fsys, "dir")`, which returns the subtree below `dir` as an `fs.FS` of its own.

## Walking a tree

`fs.WalkDir(fsys, root, fn)` calls `fn` for `root` and for every file and directory below it, in lexical order:

```go
err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
	if err != nil {
		return err // could not read root or a directory: stop the walk
	}
	if d.IsDir() && d.Name() == "node_modules" {
		return fs.SkipDir // do not go into this directory
	}
	fmt.Println(name)
	return nil
})
```

- `name` is the path from the top of `fsys`, such as `docs/guide.md`; `d.Name()` is the last element, `guide.md`.
- When `err` is not `nil`, `WalkDir` could not stat `root` or read a directory, and `d` may be `nil`. Return the error to stop, or `nil` to go on.
- Returning `fs.SkipDir` for a directory skips that directory. Returned for a file, it skips the rest of the file's directory, which is seldom what you want: return `nil` to skip a single file. `fs.SkipAll` ends the whole walk without an error.
- `d.Info()` returns the size and modification time. It may need a system call, so call it only for entries you use.

## Embedding files

A `//go:embed` comment above a package-level variable puts files into the binary at build time:

```go
//go:embed templates
var templates embed.FS
```

The variable can be a `string` or `[]byte` for a single file, or an `embed.FS` for many. Paths are relative to the package directory, and names in the `embed.FS` keep the directory: `templates/index.html`. When a pattern names a directory, files whose names start with `.` or `_` are left out unless the pattern starts with `all:`.

## Testing with fstest

`fstest.MapFS` maps names to `*fstest.MapFile` values with `Data`, `Mode` and `ModTime`. Parent directories are created as needed, so `"a/b/c.txt"` alone also gives you `a` and `a/b`. `fstest.TestFS` checks that an `fs.FS` implementation behaves correctly, which is useful when you write your own.

## Your task

Write `Summarize`: walk the tree below `root` and count files, directories, bytes and extensions, and find the largest file. Skip names that start with `.`, except `root` itself, and return the error for a missing `root`. The tests use a `MapFS`; the program runs the same function on files embedded from the `sample` directory.
