A program often needs files besides its code: HTML and CSS for a web UI, SQL migrations, templates, a JSON table. Shipping them next to the binary means the program must find them at run time and fails when someone copies only the executable. A `//go:embed` directive makes the go command read the files at build time and store them in the binary instead.

The directive goes right above a package-level variable, and the variable's type decides what you get:

```go
import "embed"

//go:embed version.txt
var version string     // the file's contents

//go:embed static/index.html
var indexPage []byte   // the same, as bytes

//go:embed static
var static embed.FS    // a read-only tree of files
```

`string` and `[]byte` take exactly one file; a pattern that matches more stops the build with `multiple files for type string`. `embed.FS` takes any number of files and directories, and one directive may list several patterns separated by spaces. The file must import `embed`; when you only use `string` or `[]byte`, write `import _ "embed"`.

## Patterns

Patterns are paths relative to the directory of the source file, with forward slashes on every system. They may name only files in that directory or below it in the same module: `../shared/logo.png` is rejected as an invalid pattern. A pattern that matches nothing is a build error, so a missing file shows up at build time, not when a user opens the page.

When a pattern names a directory, everything under it is embedded except files whose names start with `.` or `_`. That keeps editor backups and drafts out of the binary. Write `all:static` to include them as well. A glob such as `static/*` includes the ones directly inside `static`, because the glob names them itself.

## Using an embed.FS

`embed.FS` implements `fs.FS`, so the functions of `io/fs` work on it: `fs.ReadFile`, `fs.ReadDir`, `fs.Glob`, `fs.WalkDir`. Names inside it include the directory from the pattern: the file is `static/css/site.css`, not `css/site.css`. `fs.Sub(static, "static")` returns a view rooted at `static/`, which is what you want to hand to a web server: `http.FileServerFS(site)` serves it.

A missing name gives an error that matches `fs.ErrNotExist`, just like a missing file on disk. The value is read-only, so goroutines can share it without locking.

Embedded files make the binary larger by their size, and changing one means building again. `go run` and `go build` notice the change and rebuild.

## The example

The example embeds a text file into a `string`, a page into a `[]byte`, and the `static` directory into an `embed.FS`. It lists the tree, so you can see that `static/_draft.html` was left out, reads a file through `fs.Sub`, and sends three requests to a file server with `net/http/httptest`, which calls the handler without opening a port. In the course you can edit only `.go` files; to see a different pattern take effect, change `//go:embed static` to `//go:embed all:static` and run again.
