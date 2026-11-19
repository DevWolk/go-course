The last chapter looks at one real program. garminctl manages a Garmin watch over USB through a command-line tool, a native desktop app, a local web UI and an MCP server for AI assistants. It browses the watch's files, edits settings, manages apps and workouts, and syncs recordings with Garmin Connect. The course author wrote it in Go, and it is open source under the MIT licence. It is an independent project, not affiliated with Garmin.

garminctl is not small, but most of it is the kind of code the earlier chapters covered. Under `internal` it has three areas:

- `app` starts the process and wires the parts together;
- `containers/<feature>` holds one feature each (settings, apps, workouts, Connect sync and others), with its CLI, HTTP and MCP adapters under `ui/`;
- `ship/<package>` holds the shared infrastructure: the FIT file codec, device access, the Garmin Connect client, and the web, MCP and desktop shells.

## How this chapter works

Each of the next lessons takes one small piece of garminctl and has you rebuild it:

1. **Check a FIT file's CRC**: the checksum that guards the watch's binary files.
2. **Decode FIT records**: a binary format with `encoding/binary`, two byte orders and sizes you cannot trust.
3. **Write it back without losing anything**: encode a decoded file so that fields nobody documented survive.
4. **Keep file access inside a folder**: `os.Root`, case-insensitive names and atomic replace.
5. **Refresh a shared token once**: two mutexes and a second check.
6. **Enforce package boundaries in a test**: `go/parser` and import rules as a table.

Every piece fits in one `package main` with the standard library. The code is adapted from garminctl at the tag v0.6.5 and stays close to it; where a lesson leaves something out, such as a part of the format, its text says so. Each lesson credits the files it adapts under **Sources**, and **In real code** links to the exact lines at that tag, so you can compare your solution with the version that runs.

The tests build their inputs by hand: a few bytes of a FIT file, a temporary folder, a fake token exchange. Nothing comes from a real watch or a real account.

The pieces build on earlier chapters: errors you wrap and check with `errors.Is`, table-driven tests, `io` and `os.Root`, and mutexes. If a lesson moves fast, go back to the chapter it uses.
