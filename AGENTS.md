# go-course

Interactive Go course: a local web UI and CLI (`cmd/gocourse`) over lessons
in `_content/`. See README.md for the layout and the lesson format.

- Everything in the repository is English: code, comments, lessons, docs,
  commit messages, issues and pull requests.
- Build and test only in Docker: `make check` must pass before a commit.
  Fix lint findings rather than silence them; a `//nolint` names its linter
  and gives the reason. Make targets live in `.make/`; each one carries a
  `##` description for `make help`.
- `_content/course.json` orders the course. A lesson with `from` there is
  imported: never edit its directory by hand. Put changes in
  `tools/importcourse/overlay/<chapter>/<lesson>/` and run `make import`.
  A few changed lines go in its `edits.json`. An imported exercise gets its
  `main.go` there; Run ends with status 0 with the solution, and with the
  starting code unless `lesson.json` declares an expectation (README.md).
- Refer to another lesson with a link, `[Title](#/chapter/lesson)`, never by
  its number or as "the next lesson" across chapters: the layout changes.
- Explain a topic once; a later lesson that needs it links to that lesson.
- Lessons use the standard library only and must pass `make lessons`.
- The Go version is written in `.go-version` only; change it with
  `make go-update`. Lesson code uses the forms of that release
  (`make lessonfix`), and a newer form only after the lesson that introduces
  it. A lesson that keeps an older form on purpose is listed in
  `tools/lessonfix/fix/keep.json` with the reason.
- Imported or adapted material keeps a `sources` link with its licence.
  "In real code" links point to a tagged garminctl release with line anchors
  that were checked against that tag.
- The code follows Porto: `docs/architecture.md` says what goes into `app`,
  `containers` and `ship`, and `tests/architecture` enforces it. Read it before
  you add a package, an action or an adapter. Whatever a learner can do is one
  action, and every interface that offers it calls that action.
- The server runs code on the learner's machine: keep the loopback-only
  listener, the Host check and the API token.
- Web UI work follows modern web guidance; keep the UI free of npm and
  bundlers (vendored CodeMirror 5, `node --test` for UI helpers).
- One-line commit messages, no bodies. Branch from local `main`.
