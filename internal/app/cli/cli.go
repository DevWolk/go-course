// Package cli is the gocourse command: it parses the arguments and calls the
// command-line adapters of the containers.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/DevWolk/go-course/internal/app"
	"github.com/DevWolk/go-course/internal/containers/content"
	lessonscli "github.com/DevWolk/go-course/internal/containers/lessons/ui/cli"
	practicecli "github.com/DevWolk/go-course/internal/containers/practice/ui/cli"
	workspacecli "github.com/DevWolk/go-course/internal/containers/workspace/ui/cli"
	"github.com/DevWolk/go-course/internal/ship/clix"
)

const usage = `Usage: gocourse [-workspace DIR] COMMAND

Commands:
  serve [-addr 127.0.0.1:3999] [-open]  start the course in the browser (default)
  list                                  show lessons and progress
  path LESSON                           print the lesson's workspace directory
  run LESSON                            run the lesson's code
  check LESSON                          run the exercise tests
  watch LESSON                          check (or run) again whenever a file changes
  mcp                                   serve the tutor tools to an AI assistant over stdio
  reset LESSON                          restore the starting code
  version                               print the version

LESSON is an ID such as basics/packages, as printed by list.
`

// Run executes the command line and returns the exit status.
func Run(version string, args []string, stdout, stderr io.Writer) int {
	out, errOut := clix.NewPrinter(stdout), clix.NewPrinter(stderr)

	global := flag.NewFlagSet("gocourse", flag.ContinueOnError)
	global.SetOutput(errOut)
	global.Usage = func() { errOut.Printf("%s", usage) }
	root := global.String("workspace", "", "directory for your code and progress")

	if err := global.Parse(args); err != nil {
		return 2
	}

	cmd, rest := "serve", global.Args()
	if len(rest) > 0 {
		cmd, rest = rest[0], rest[1:]
	}

	if cmd == "version" {
		out.Printf("%s\n", version)
		return 0
	}

	// A closed terminal or a stop request ends lesson code like Ctrl+C does;
	// the default handling would exit before the runner stops it.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	err := command{version: version, out: out, errOut: errOut}.run(ctx, *root, cmd, rest)

	switch {
	case err == nil:
		return 0
	case errors.Is(err, clix.ErrUsage):
		errOut.Printf("%s", usage)
		return 2
	case !errors.Is(err, clix.ErrFailed):
		errOut.Printf("gocourse: %v\n", err)
	}

	return 1
}

type command struct {
	version     string
	out, errOut *clix.Printer
}

func (c command) run(ctx context.Context, root, name string, args []string) error {
	if root == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}

		root = filepath.Join(dir, "gocourse")
	}

	a, err := app.Open(root)
	if err != nil {
		return err
	}

	switch name {
	case "serve":
		return c.serve(ctx, a, args)
	case "list":
		return lessonscli.Command{Actions: a.Lessons, Out: c.out}.List()
	case "mcp":
		return a.MCP(c.version).Run(ctx, &mcp.StdioTransport{})
	case "path", "reset", "run", "check", "watch":
		if len(args) != 1 {
			return clix.ErrUsage
		}

		id := strings.Trim(args[0], "/")

		return explain(id, c.lesson(ctx, a, name, id))
	default:
		return clix.ErrUsage
	}
}

// lesson runs a command that works on one lesson.
func (c command) lesson(ctx context.Context, a *app.App, name, id string) error {
	files := workspacecli.Command{Actions: a.Workspace, Out: c.out}
	code := practicecli.Command{Actions: a.Practice, Out: c.out, ErrOut: c.errOut}

	switch name {
	case "path":
		return files.Path(id)
	case "reset":
		return files.Reset(id)
	case "run":
		return code.Run(ctx, id)
	case "check":
		return code.Check(ctx, id)
	default:
		return code.Watch(ctx, id)
	}
}

// explain names the lesson an error is about.
func explain(id string, err error) error {
	switch {
	case err == nil || errors.Is(err, clix.ErrFailed):
		return err
	case errors.Is(err, content.ErrNoLesson):
		return fmt.Errorf("no lesson %q; see gocourse list", id)
	default:
		return fmt.Errorf("%s: %w", id, err)
	}
}
