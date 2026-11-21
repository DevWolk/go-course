Programs often take a file name from outside and open it inside a directory they own: a web server serving `static/`, a tool unpacking an archive into a folder, a backup restoring files. The obvious code is not safe:

```go
f, err := os.Open(filepath.Join(dir, name)) // name comes from outside
```

If `name` is `../../home/user/.ssh/id_ed25519`, `filepath.Join` resolves the `..` elements and the result points outside `dir`. Checking the name first with `filepath.IsLocal(name)` stops that, but not a symbolic link inside `dir` that points somewhere else: the name looks local and the operating system follows the link.

## os.Root

Go 1.24 added `os.Root`. You open a directory once, and every method resolves names inside that directory only:

```go
root, err := os.OpenRoot(dir)
if err != nil {
	return err
}
defer root.Close()

f, err := root.Open(name) // fails if name leads outside dir
```

A name that leaves the directory fails with an error, whether through `..`, an absolute path or a symbolic link. Relative symbolic links that stay inside the root still work, and so does a `..` that ends up inside; an absolute symbolic link fails even when it points inside. On Unix, `os.Root` holds an open handle to the directory and resolves names with the `openat` family of system calls, so a link that is swapped while a call runs cannot lead it outside either. The Go blog post below explains the design and the platforms where it is weaker.

`Root` has the usual file operations as methods: `Open`, `Create`, `OpenFile`, `Mkdir`, `Remove`, `Stat`, `Lstat` and `OpenRoot` for a subdirectory. Go 1.25 added more, including `MkdirAll`, `ReadFile`, `WriteFile`, `RemoveAll` and `Rename`. For a single file, `os.OpenInRoot(dir, name)` does the same as `OpenRoot(dir)` followed by `Open(name)`.

`root.FS()` returns an `fs.FS` with the same protection, so the `io/fs` code from the previous lesson can walk a directory safely. `os.DirFS(dir)` does not protect: its documentation says that it follows a symbolic link out of the directory just like `os.Open`.

The documentation lists what `Root` does not stop: crossing into another mounted file system, Linux bind mounts, `/proc` special files and device files. It also lists differences between platforms.

## Run it

The example makes a temporary directory with `secret.txt` next to a `data/` directory, opens `data/` as a root, and reads several names through it. Then it creates a symbolic link inside `data/` that points to `secret.txt` and reads it four ways: `os.ReadFile` and `os.DirFS` follow the link, the root and its `FS` refuse it. On Windows, creating a symbolic link may need extra rights; the program then says so and skips that part.
