# Go, interactively

An interactive Go course that runs on your machine, with 398 lessons: 261 in
the course and 137 practice problems. It starts with
[A Tour of Go](https://go.dev/tour/), adds tests to the Tour's exercises, and
continues with chapters the Tour does not cover, built on
[Go by Example](https://gobyexample.com/), the
[Exercism Go track](https://exercism.org/tracks/go) and
[Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests). Lessons
link to the places in [garminctl](https://github.com/DevWolk/garminctl), a real
Go application, where the same idea does real work.

Each lesson has an explanation, code you can edit and run, and often an
exercise that tests check. Your code lives in ordinary files, so you can also
work in your own editor and terminal.

## Run the course

The course runs in Docker, like its build. You need Docker with Compose v2 and
`make`:

```sh
make serve    # build and start the course in the background
make logs     # the server's log
make stop     # stop it
```

Then open <http://127.0.0.1:3999/>. The first `make serve` builds the toolchain
image, which takes a few minutes. Run `make serve` again after pulling changes:
it rebuilds the course and restarts the server. Your code and progress are kept
in `.cache/workspace` in the checkout; `make down` and `make clean` leave them.
Starting code that you have not changed follows the lesson when it is updated.
A file that you have edited stays yours, and Reset replaces it with the current
starting code.
To use another port, put `COURSE_PORT := 4000` in `.make/options.local.mk`.

The same commands work from a terminal:

```sh
make gocourse ARGS="list"                          # lessons and progress
make gocourse ARGS="path basics/packages"          # the lesson's directory
make gocourse ARGS="run basics/packages"           # run the code
make gocourse ARGS="check flowcontrol/exercise-loops-and-functions"  # run the tests
make gocourse ARGS="reset basics/packages"         # restore the starting code
make gocourse ARGS="watch flowcontrol/exercise-loops-and-functions"  # check again on every save
```

`watch` suits learners who prefer their own editor: open the directory that
`path` prints, and every save reruns the check (or the program, for
examples). `make help` lists every target.

**Playground** in the web UI copies the lesson to the clipboard in the Go
Playground's multi-file format and opens <https://go.dev/play/>; paste it there
to share or run it on go.dev. Nothing is sent until you paste it.

### With an AI assistant

`make mcp` serves tutor tools over stdio to an MCP client. Run it with `-s` so
that make prints nothing of its own, for example:

```sh
claude mcp add gocourse -- make -s -C /path/to/go-course mcp
```

The assistant can list lessons (`course_list`), read a lesson and your current
code (`lesson_get`), run it (`lesson_run`) and run an exercise's tests
(`lesson_check`). It cannot change your files or read solutions, and its
instructions ask it to give hints rather than answers.

### Without Docker

The course also runs with Go on the host. It needs Go 1.27 or newer on `PATH`
and builds and runs lessons with that toolchain:

```sh
go run ./cmd/gocourse serve -open    # opens the course in the browser
go install ./cmd/gocourse            # gocourse list, gocourse check ..., gocourse mcp
```

Your code and progress are then kept under the user configuration directory
(`~/.config/gocourse` on Linux, `%AppData%\gocourse` on Windows). Use
`-workspace DIR` to keep them elsewhere, for example
`-workspace .cache/workspace` to share them with the Docker setup.

The server listens on loopback only and runs code on your machine: it refuses
other host names, and every API request must carry a token that only the
served page can read. In Docker it listens on all interfaces of its container,
and Compose publishes the port on host loopback only.

## Content

| Part | Source | Licence |
| --- | --- | --- |
| A Tour of Go: text, examples, helper packages | [golang/website](https://github.com/golang/website) `_content/tour`, [golang/tour](https://github.com/golang/tour) | BSD-3-Clause, [LICENSES](LICENSES) |
| Tests for the Tour's exercises, course text, later chapters | this repository | MIT |
| Go by Example: text and programs of 34 examples | [Go by Example](https://github.com/mmcgrana/gobyexample) | CC BY 3.0, [LICENSES](LICENSES) |
| Exercises and the Practice part: code, tests and their text | [Exercism Go track](https://github.com/exercism/go) | MIT, [LICENSES](LICENSES) |
| Test first and Testing: adapted examples and five chapters | [Learn Go with Tests](https://github.com/quii/learn-go-with-tests) | MIT, [LICENSES](LICENSES) |
| Case study: adapted code | [garminctl](https://github.com/DevWolk/garminctl) v0.6.5 | MIT |
| Editor | [CodeMirror 5](https://codemirror.net/5/) | MIT |

Every imported or adapted lesson links to its source. Lessons link to the
primary documentation they rely on and often to the matching
[Go by Example](https://gobyexample.com/) page.

## Develop

Build and test in Docker. The targets live in [.make](.make/); `make help`
lists them.

```sh
make check    # vet, lint, race tests, every lesson, UI tests, govulncheck
make bash     # a shell in the build container
```

`make lessons` checks the course as a learner meets it: every example behaves
as its lesson says, and every exercise fails with its starting code (a
refactoring exercise passes) and passes with its solution.

### Go version

The course targets the latest stable Go release. The version is written in
`.go-version` and nowhere else; a test checks the files that repeat it.

```sh
make go-update VERSION=1.28.0   # new image, go.mod files, go fix over the lessons, make check
```

`go fix` rewrites lesson code to the forms of that release. A lesson keeps an
older form when it is the lesson's subject or when the code is bad on purpose;
`tools/lessonfix/fix/keep.json` lists these lessons with the reason. Code uses
a newer form only after the lesson that introduces it. After an update, read
the release notes for lessons worth adding.

### Layout

- `_content/`: the course: `course.json` and one directory per chapter and
  lesson. The `_` prefix keeps the go tool away from the lesson code; each
  lesson builds as its own module `lesson`.
- `cmd/gocourse`: the command; `internal/app` wires it.
- `internal/containers`: one directory per feature, with its behaviour and, in
  `ui/`, what the web page, the terminal and AI assistants see of it.
- `internal/ship`: what the features share, such as running Go code, files on
  disk and the web server with the page.
- `tests/architecture`, `tests/contracts`: the rules of the design, and what
  each interface returns.
- `tools/lessonfix`: `go fix` over the lessons.
- `tools/importcourse`: builds the imported lessons from upstream sources and
  applies `overlay/`, the course's additions to them.

[docs/architecture.md](docs/architecture.md) explains the design and says where
to add things.

### Lesson format

```
_content/course.json                     the layout: title, parts, chapters and lessons in order
_content/chapter/lesson/lesson.json
_content/chapter/lesson/lesson.md
_content/chapter/lesson/code/            files the learner sees; top-level non-test .go files are editable
_content/chapter/lesson/solution/        replacements for editable files
```

`course.json` is the only place that orders the course and names its parts
and chapters. A lesson ID is `chapter/lesson`, the two directory names.
Moving a lesson within its chapter keeps the learner's code and progress;
moving it to another chapter gives it a new ID, and the lesson starts afresh.

```json
{
  "title": "Go, interactively",
  "parts": [
    {
      "title": "A Tour of Go",
      "chapters": [
        {
          "slug": "basics",
          "title": "Packages, variables, and functions",
          "summary": "optional",
          "lessons": [
            {"slug": "packages", "from": ["tour:basics/packages"]},
            "hand-written-lesson"
          ]
        }
      ]
    }
  ]
}
```

A lesson written as its slug is hand-written. A lesson with `from` is
imported: `make import` builds it from the upstream material named there:
`tour:<article>/<slide>`, `gobyexample:<example>`, `exercism:<exercise>`,
and `lgwt:<chapter>` for a Learn Go with Tests chapter as text, or
`lgwt:<chapter>:<code directory>` for an exercise from that chapter's code.

`lesson.json` holds `title`, `kind` (`text`, `example`, `exercise`), links
(`sources`, `realCode`, `references`) and, for code that does not finish
cleanly on purpose, an expectation with its `reason`:

- `"expect": "build-error"`: an example that shows a compile error, or an
  exercise whose starting code does not build until the learner writes the
  missing part.
- `"exitCode": N`: the status the program ends with, such as 2 for an example
  that panics to show a panic, or for an exercise whose starting code fails
  with the bug the exercise fixes.
- `"expect": "tests-pass"`: a refactoring exercise, whose starting code works
  and passes the tests; the learner rewrites it so that they keep passing.
- `"expect": "tests-build-error"`: an exercise whose program runs but whose
  tests do not build until the learner declares the names they use, which the
  lesson asks for first.

Every other program ends on its own with status 0. An exercise needs tests in
`code/` and a `solution/`; its tests build with the starting code, and its
solution builds, passes the tests and its program exits 0. `make lessons`
checks all of this.

`"race": true` makes Check run an exercise's tests with the race detector, for
exercises whose code several goroutines run. Where the detector is not
available, which needs a C compiler on Linux and Windows, the tests run without
it and the output says so. The Docker setup has it.

Top-level `.go` files in `code/` other than tests are the learner's to edit.
`"readOnly": ["common.go"]` keeps listed files read-only, such as the types an
exercise's tests rely on.

An imported lesson gets these fields from a `lesson.json` in its overlay
directory, which is merged into the imported one key by key.

### Imported lessons

`make import` checks out the upstream repositories at the commits pinned in
`tools/importcourse/sources.json` into `.cache/src`, then rewrites the
directories of the imported lessons. It does not touch hand-written lessons.
The imported lessons are committed; CI checks them and does not import.

Change an imported lesson only through
`tools/importcourse/overlay/<chapter>/<lesson>/`, whose files replace the
imported ones, and rerun `make import`. For a few changed lines, an
`edits.json` in the overlay lists replacements, `{"file": "lesson.md", "old":
"...", "new": "..."}`, applied to the imported files; each old text must occur
exactly once, so the import stops when an upstream change moves it. To move to a newer upstream version,
change its commit in `sources.json`.

An Exercism exercise ships without a program; its overlay adds `code/main.go`,
which calls the learner's functions so that Run shows what they return. An
`intro.md` in the overlay opens the lesson text in place of Exercism's
introduction, with links to the lessons that teach the concepts it uses. The
importer ends a practice problem with the names its test files declare, which
the learner's code cannot declare again.
