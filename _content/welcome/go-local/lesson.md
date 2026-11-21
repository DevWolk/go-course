Your code is saved as you type, in ordinary files on your disk. The path is shown under the output of every lesson with code. Each lesson directory is a small Go module, so you can open it in your own editor and work with the usual tools:

```
cd "$(gocourse path basics/packages)"
go run .
go test
```

The `gocourse` command does the same from a terminal:

- `gocourse list` shows every lesson and your progress.
- `gocourse run LESSON` runs a lesson's code.
- `gocourse check LESSON` runs an exercise's tests and records it as done when they pass.
- `gocourse reset LESSON` restores the starting code.

The browser and the terminal share the same files and progress, so you can switch between them at any time.
