// Command gocourse serves the interactive Go course on localhost and checks
// lessons from the terminal.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/practice"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/server"
	"github.com/DevWolk/go-course/internal/tutor"
	"github.com/DevWolk/go-course/internal/workspace"
)

var version = "dev"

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

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// console writes to a terminal and keeps the first write error.
type console struct {
	w   io.Writer
	err error
}

func (c *console) printf(format string, a ...any) {
	if c.err == nil {
		_, c.err = fmt.Fprintf(c.w, format, a...)
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	out, errOut := &console{w: stdout}, &console{w: stderr}

	global := flag.NewFlagSet("gocourse", flag.ContinueOnError)
	global.SetOutput(stderr)
	global.Usage = func() { errOut.printf("%s", usage) }
	root := global.String("workspace", "", "directory for your code and progress")

	if err := global.Parse(args); err != nil {
		return 2
	}

	cmd, rest := "serve", global.Args()
	if len(rest) > 0 {
		cmd, rest = rest[0], rest[1:]
	}

	if cmd == "version" {
		out.printf("%s\n", version)
		return 0
	}

	c, store, err := open(*root)
	if err != nil {
		errOut.printf("gocourse: %v\n", err)
		return 1
	}

	// A closed terminal or a stop request ends lesson code like Ctrl+C does;
	// the default handling would exit before the runner stops it.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	switch cmd {
	case "serve":
		err = serve(ctx, c, store, rest, errOut)
	case "list":
		err = list(c, store, out)
	case "mcp":
		err = tutor.New(c, store, runner.Runner{}).Server(version).Run(ctx, &mcp.StdioTransport{})
	case "path", "run", "check", "reset", "watch":
		return lessonCommand(ctx, cmd, c, store, rest, out, errOut)
	default:
		errOut.printf("%s", usage)
		return 2
	}

	if err != nil {
		errOut.printf("gocourse: %v\n", err)
		return 1
	}

	return 0
}

func open(root string) (*content.Course, *workspace.Store, error) {
	c, err := content.Load(course.Content())
	if err != nil {
		return nil, nil, fmt.Errorf("course content: %w", err)
	}

	if root == "" {
		if root, err = workspace.DefaultRoot(); err != nil {
			return nil, nil, err
		}
	}

	store, err := workspace.Open(root)

	return c, store, err
}

func serve(ctx context.Context, c *content.Course, store *workspace.Store, args []string, errOut *console) error {
	fl := flag.NewFlagSet("serve", flag.ContinueOnError)
	fl.SetOutput(errOut.w)
	addr := fl.String("addr", "127.0.0.1:3999", "loopback address to listen on")
	openBrowser := fl.Bool("open", false, "open the course in the default browser")
	container := fl.Bool("container", false, "allow any interface; only inside a container that publishes the port on loopback")

	if err := fl.Parse(args); err != nil {
		return err
	}

	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		return err
	}

	if ip := net.ParseIP(host); !*container && host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return errors.New("the course runs code on this machine; listen on a loopback address only")
	}

	if _, err := exec.LookPath("go"); err != nil {
		return errors.New("the go command is not on PATH; install Go from https://go.dev/dl/")
	}

	srv, err := server.New(c, store, runner.Runner{}, slog.New(slog.NewTextHandler(errOut.w, nil)))
	if err != nil {
		return err
	}

	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", *addr)
	if err != nil {
		return err
	}

	url := courseURL(ln.Addr())
	hs := &http.Server{Handler: srv.Handler(ln.Addr().String()), ReadHeaderTimeout: 10 * time.Second}
	hs.RegisterOnShutdown(srv.Close) // stop running lessons so their requests end

	defer srv.Close()

	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		<-ctx.Done()

		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		_ = hs.Shutdown(shutdown) // exiting either way
	}()

	errOut.printf("Course: %s\nPress Ctrl+C to stop.\n", url)

	if *openBrowser {
		if err := browse(context.WithoutCancel(ctx), url); err != nil {
			errOut.printf("Open the address above in a browser: %v\n", err)
		}
	}

	if err := hs.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	<-stopped

	return nil
}

// courseURL is the address a browser opens for a server listening on addr.
// A server on every interface, inside a container, is reached on 127.0.0.1.
func courseURL(addr net.Addr) string {
	host, port, _ := net.SplitHostPort(addr.String())
	if ip := net.ParseIP(host); ip == nil || ip.IsUnspecified() {
		host = "127.0.0.1"
	}

	if port == "80" {
		return "http://" + strings.TrimSuffix(net.JoinHostPort(host, port), ":80") + "/"
	}

	return "http://" + net.JoinHostPort(host, port) + "/"
}

func browse(ctx context.Context, url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", url) //nolint:gosec // G204: the URL is the server's own loopback address
	case "darwin":
		cmd = exec.CommandContext(ctx, "open", url) //nolint:gosec // G204: the URL is the server's own loopback address
	default:
		cmd = exec.CommandContext(ctx, "xdg-open", url) //nolint:gosec // G204: the URL is the server's own loopback address
	}

	return cmd.Start()
}

func list(c *content.Course, store *workspace.Store, out *console) error {
	p, err := store.Progress()
	if err != nil {
		return err
	}

	for _, ch := range c.Chapters {
		out.printf("%s\n", ch.Title)

		for _, l := range ch.Lessons {
			mark := " "
			if p[l.ID].Done {
				mark = "x"
			}

			out.printf("  [%s] %-40s %s\n", mark, l.ID, l.Title)
		}
	}

	return out.err
}

func lessonCommand(ctx context.Context, cmd string, c *content.Course, store *workspace.Store, args []string, out, errOut *console) int {
	if len(args) != 1 {
		errOut.printf("%s", usage)
		return 2
	}

	l, ok := c.Lesson(strings.Trim(args[0], "/"))
	if !ok {
		errOut.printf("gocourse: no lesson %q; see gocourse list\n", args[0])
		return 1
	}

	if !l.HasCode() {
		errOut.printf("gocourse: %s has no code\n", l.ID)
		return 1
	}

	dir, err := store.Prepare(l)
	if err == nil {
		switch cmd {
		case "path":
			out.printf("%s\n", dir)
			return 0
		case "reset":
			err = store.Reset(l)
		case "watch":
			_, next := c.Neighbours(l.ID)
			return watch(ctx, l, next, store, dir, out, errOut)
		default:
			return runLesson(ctx, cmd == "check", l, store, out, errOut)
		}
	}

	if err != nil {
		errOut.printf("gocourse: %v\n", err)
		return 1
	}

	return 0
}

func runLesson(ctx context.Context, test bool, l *content.Lesson, store *workspace.Store, out, errOut *console) int {
	res, err := practice.Do(ctx, store, runner.Runner{}, l, test)
	if err != nil {
		errOut.printf("gocourse: %s: %v\n", l.ID, err)
		return 1
	}

	out.printf("%s", res.Output)
	printTests(out, res.Tests)

	// An example that fails to build or ends with the status its lesson
	// declares, such as a panic it shows on purpose, did what it should.
	if !test && res.BuildFailed && l.Kind == content.KindExample && l.Expect == content.ExpectBuildError {
		out.printf("the code does not build, as this lesson expects\n")
		return 0
	}

	if !test && !res.BuildFailed && !res.TimedOut && res.ExitCode != 0 {
		if l.Kind == content.KindExample && res.ExitCode == l.ExitCode {
			out.printf("exit status %d, as this lesson expects\n", res.ExitCode)
			return 0
		}

		out.printf("exit status %d\n", res.ExitCode)
	}

	if !res.Passed {
		return 1
	}

	return 0
}

func printTests(out *console, tests []runner.TestResult) {
	for _, t := range tests {
		state := "FAIL"

		switch {
		case t.Passed:
			state = "ok  "
		case t.Skipped:
			state = "skip"
		}

		out.printf("%s %s\n", state, t.Name)

		if !t.Passed {
			out.printf("%s", t.Output)
		}
	}
}
