package cli

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"os/exec"
	"runtime"

	"github.com/DevWolk/go-course/internal/app"
	"github.com/DevWolk/go-course/internal/ship/web"
)

func (c command) serve(ctx context.Context, a *app.App, args []string) error {
	fl := flag.NewFlagSet("serve", flag.ContinueOnError)
	fl.SetOutput(c.errOut)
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

	srv, err := a.Web(slog.New(slog.NewTextHandler(c.errOut, nil)))
	if err != nil {
		return err
	}

	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", *addr)
	if err != nil {
		return err
	}

	url := web.URL(ln.Addr())
	c.errOut.Printf("Course: %s\nPress Ctrl+C to stop.\n", url)

	if *openBrowser {
		if err := browse(context.WithoutCancel(ctx), url); err != nil {
			c.errOut.Printf("Open the address above in a browser: %v\n", err)
		}
	}

	return srv.Serve(ctx, ln)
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
