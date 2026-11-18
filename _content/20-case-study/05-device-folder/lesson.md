garminctl can work on a folder instead of a watch: a mounted watch, or a copy of the watch's `GARMIN` folder for offline work and tests. Its `DirFS` type serves that folder through the same interface as a real device. Two concerns shape it.

**Paths come from outside.** A path can come from the command line, the web UI or an MCP client. `GARMIN/../../.ssh/id_ed25519` must not reach a file outside the folder, and neither may a symbolic link inside the folder that points out of it.

**The watch ignores case.** The watch is not strict about case, so `garmin/settings/settings.fit` names `GARMIN/Settings/Settings.fit`. On Linux the file system is strict about case, so the program has to find the real name itself.

## os.Root

`os.OpenRoot(dir)` (Go 1.24) returns an `*os.Root`. Its methods (`Open`, `OpenFile`, `Stat`, `Remove`, and since Go 1.25 also `ReadFile`, `WriteFile`, `Rename` and more) take names relative to that directory and refuse any name that would lead out of it, through `..` or through a symbolic link:

```go
r, _ := os.OpenRoot("/media/watch")
_, err := r.ReadFile("GARMIN/link") // link points outside
// err: openat GARMIN/link: path escapes from parent
```

`os.Root` replaces the error-prone checks with `filepath.Clean` and string prefixes. The code still rejects `.` and `..` itself, so that a mistake gets a clear error before it reaches the file system.

## Case-insensitive lookup

`resolve` walks the path one element at a time. For each element it lists the current folder and takes the entry with exactly that name or, if there is none, the first that matches ignoring case (`findFold`, given). An exact match must win: a strict file system can hold `a.fit` and `A.FIT` side by side. garminctl lists the folder even when the typed name exists, because on a file system that ignores case, such as Windows', a direct lookup succeeds without telling the name on disk.

When a file is about to be created, the last element may be missing; it keeps the spelling the caller typed. A missing folder on the way is `ErrNotFound`.

## Atomic replace

`root.WriteFile` truncates the existing file and writes the new bytes into it. If the program crashes or the disk fills up halfway, the file is left damaged. The usual fix is to write a new file next to the old one and rename it over the old name:

1. Create a temporary file in the same folder with a name nobody else uses. `os.Root` has no `CreateTemp`, so open `".tmp-" + rand.Text()` (from `crypto/rand`) with `os.O_WRONLY|os.O_CREATE|os.O_EXCL`: `O_EXCL` fails instead of opening an existing file.
2. Write the data, then `Sync` it, so the data is on disk before any name points to it, and `Close` it.
3. `Rename` it over the target.
4. If any step fails, remove the temporary file. A deferred function can do that for every path: after a successful rename the temporary name is gone, so ignore `fs.ErrNotExist` there.

On Unix, `rename` replaces the target in one step: a reader sees the old file or the new one, never a mix. The `os.Rename` documentation warns that on other platforms, Windows included, it is not atomic even within one folder.

The same folder matters too: `os.Rename` warns that restrictions may apply across folders, and on Linux, for example, a rename between two file systems fails.

In garminctl the two halves live in two places: `DirFS` confines paths with `os.Root`, and the account store writes its file with `os.CreateTemp` and a rename (`MoveFileEx` on Windows). This exercise puts them together.

## Your task

1. Write `resolve` as its comment describes.
2. Make `Replace` atomic. It starts as a plain `WriteFile`; the tests check that the file at the path is a new file after `Replace` (`os.SameFile` reports false), that the folder holds no temporary file afterwards, and that a failed rename cleans up.

The program writes a file under two spellings, reads it under a third and shows that `..` and a missing folder are refused.
