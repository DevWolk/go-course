Your code is saved as you type, in ordinary files on your disk. The page shows the lesson's directory under the output. Each lesson directory is a small Go module, so you can open it in your own editor and work with the usual tools. It is created when you first open the lesson, or name it in a `gocourse` command.

Which commands to use depends on how you started the course.

## In Docker

`make serve` runs the course in a container, and Go need not be installed on your machine. Your files are in `.cache/workspace/lessons/` in the checkout of the course. Call the `gocourse` command through `make`, in the checkout:

```
make gocourse ARGS="run basics/packages"
```

`make bash` opens a shell in the container, which has the `go` command:

```
cd .cache/workspace/lessons/basics/packages
go run .
```

## With Go on your machine

Without Docker you need the `gocourse` command itself: `go install ./cmd/gocourse` in the checkout installs it into `$(go env GOPATH)/bin`, which must be on your `PATH`. `gocourse path` prints the directory of a lesson:

```
cd "$(gocourse path basics/packages)"
go run .
```

## The commands

- `gocourse list` shows every lesson and your progress.
- `gocourse path LESSON` prints the lesson's directory.
- `gocourse run LESSON` runs a lesson's code.
- `gocourse check LESSON` runs an exercise's tests and records it as done when they pass.
- `gocourse watch LESSON` checks an exercise again whenever you save a file.
- `gocourse reset LESSON` restores the starting code.

In Docker the part after `gocourse` goes into `ARGS`: `make gocourse ARGS="list"`.

In the directory of an exercise, `go test` runs its tests. An example has no tests, so in `basics/packages` it prints `no test files`.

The browser and the terminal share the same files and progress, so you can switch between them at any time.
