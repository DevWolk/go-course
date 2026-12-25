# How the course is built

Read this before you change the code of gocourse. The lessons and their format
are described in the [README](../README.md#content).

The code follows [Porto](https://github.com/Mahmoudz/Porto): features live in
*containers*, what they share lives in the *ship*, and every use case is an
*action*. [garminctl](https://github.com/DevWolk/garminctl) uses the same three
directories, so what you know about one repository helps in the other.

## Overview

```text
cmd/gocourse              starts the command
internal/app              builds everything for one process: web UI, tutor tools
internal/app/cli          the command line: arguments, usage text, exit status
internal/containers/
    content               the authored course: chapters, lessons, checks
    progress              which lessons are done
    workspace             the learner's files            http  cli
    practice              run, check and watch           http  mcp  cli
    lessons               outline, pages, solutions      http  mcp  cli
internal/ship/
    web                   web server, security checks, the page itself (ui/)
    httpx, clix           helpers of the HTTP and the terminal adapters
    runner                go build, go test and the program, with limits
    hostfile              files on the learner's disk
    fault                 kinds of errors
tests/architecture        the import rules
tests/contracts           what the page, a terminal and an assistant get
tools/                    importer and go fix for the lessons
```

One request, from the page's Check button:

```text
ship/web            checks the Host header, finds the route
ship/httpx          checks the token
practice/ui/http    takes the lesson ID from the path
practice            CheckAction: finds the lesson, runs its tests, records it
   content          the lesson
   queue            waits until there is room; the page can ask for many runs
   workspace        the learner's files
   ship/runner      go test
   progress         done
ship/httpx          writes the result, or the status of the error
```

`gocourse check` and the tool `lesson_check` call the same action, without the
queue: they serve one request at a time.

## Parts of a container

| Part | What it is |
| --- | --- |
| Models | The types the container is about. |
| Action | One use case: a type named `...Action` with one exported method, `Run`. It finds the lesson, applies the rules and returns data or an error. |
| Task | A step that actions share: an unexported function, or a method of a store. |
| Store | The only code that touches a container's files on disk. `workspace` and `progress` have one. |
| Adapter | `ui/http`, `ui/mcp` or `ui/cli`. It reads the input of one interface, calls an action and shows the result. |

`New` returns a container's actions, ready to use. Their dependencies are
unexported, so an adapter can call an action and cannot reach the store or the
runner behind it.

An error of a container says what kind it is (`fault.NotFound`,
`fault.Invalid`, …), and `ship/httpx` turns the kind into a status. An adapter
answers with a status of its own only where HTTP has one for that case: a file
that changed on disk (412) and code that `gofmt` cannot read (422). The
terminal and the assistant add where to find the lesson IDs.

## Rules

[`tests/architecture`](../tests/architecture/architecture_test.go) runs with
`make check` and fails when the code breaks one of these. A *core* is a
container without its adapters.

| Rule | Reason |
| --- | --- |
| The ship imports no container, and none of its packages imports the web shell. | Shared code does not depend on a feature. |
| Containers import each other only along the edges below. | A new dependency is a decision. |
| A core imports no HTTP, no flags and no adapter helper, and prints nothing. | It works the same behind every interface and is tested without one. |
| Only adapters, the app and the tools use third-party libraries. | Dependencies stay few. |
| An adapter imports its own container, the types of `content` and the helper of its interface. | An interface of one feature does not depend on another feature. |
| Of the containers and the ship, an adapter calls only actions and its helper. | A use case cannot hide in an interface. |
| An action has one exported method, `Run`, and hides its dependencies. Nothing else in a core uses an action. | One use case each; what two share is a task. |
| Only `internal/app` opens stores and builds actions, and only `cmd/gocourse` imports it. | One place shows how the parts fit, and each file has one owner in a process. |

```text
lessons ──┬─> workspace ──> content
practice ─┤
          ├─> progress
          └─> content
```

## Where to add things

| To add | Do this |
| --- | --- |
| Something a learner can do | An action in the container it belongs to, and a field in its `Actions`. |
| An HTTP route | `RegisterRoutes` in the container's `ui/http`. Every route registered there gets the token check. |
| A tool for the assistant | `RegisterTools` in `ui/mcp`. No tool writes the learner's files or shows a solution. |
| A command | A method in `ui/cli`, then the `switch` and the usage text in [`internal/app/cli`](../internal/app/cli/cli.go). |
| A container | A directory with its core and `ui/`, its edges in the architecture test, and its actions and adapters in [`internal/app`](../internal/app/app.go). |
| A status for a new kind of error | A kind in `ship/fault` and its status in `ship/httpx`. |

## Where this differs from Porto

- A container has a flat package instead of `Actions/`, `Tasks/` and `Models/`
  directories. In Go a directory is a package, so these would have to import
  each other and export everything they share.
- `content` and `progress` have no adapters. Nobody asks for them alone:
  `lessons` shows both.
- There are no base classes for actions. Go has no inheritance; the
  architecture test checks their shape instead.
- There are no transformers for every answer. The types that a core returns
  carry their JSON names, as in garminctl. An adapter has a type of its own
  where its interface shows something else: the page gets HTML, and the
  assistant gets descriptions of the fields.
- The page is one part of the web shell and not split by container: its script
  has one state, the open lesson.
