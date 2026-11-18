An `embed.FS` behaves like a small read-only disk. Code that works on an `fs.FS` does not care whether the files come from the binary, from `os.DirFS("testdata")` in a test, or from a zip archive, so write helpers against `fs.FS` and pass the embedded value in.

The `io/fs` functions you need most:

```go
data, err := fs.ReadFile(fsys, "greetings/en.txt") // whole file
entries, err := fs.ReadDir(fsys, "greetings")      // sorted by name
matches, err := fs.Glob(fsys, "greetings/*.txt")
```

Names in an `fs.FS` always use forward slashes and never start with `/`, on every system; `fs.ValidPath` defines the rules. An `embed.FS` rejects a name that breaks them, such as `greetings/../main.go`, with an error that matches `fs.ErrNotExist`, so a name built from user input cannot reach anything outside the embedded files.

A `var` with a `//go:embed` directive gets its files when the program is built. Without the directive an `embed.FS` is an empty file system: the program compiles, and every read fails.

## Your task

The `greetings` directory holds one file per language, `en.txt`, `de.txt` and `es.txt`, and a `_notes.txt` for translators that is not a greeting.

1. Add a `//go:embed` directive so that `greetings` holds the directory. Pick a pattern that leaves `_notes.txt` out.
2. Implement `Greeting(lang)`: read `greetings/<lang>.txt` from the embedded files and return its contents without surrounding white space. For a language without a file, return an error that matches `fs.ErrNotExist`; the error from `fs.ReadFile` already does, and you can wrap it with `%w` to add context.
3. Implement `Languages()`: list the directory and return the file names without `.txt`, sorted.

The tests run in an empty temporary directory, so code that reads `greetings/` from disk with `os.ReadFile` fails them. That is the point of embedding: the binary has to work wherever it is copied.
