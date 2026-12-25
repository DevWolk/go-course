// Package web is the shell of the browser interface: it serves the page and
// mounts the API routes that the containers register.
//
// The API runs code on the learner's machine, so every request must come to
// a loopback host name (no DNS rebinding) and every API request must carry the
// per-process token that only the served page can read (no cross-site use).
package web

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/DevWolk/go-course/internal/ship/httpx"
)

//go:embed ui
var uiFiles embed.FS

// Feature adds the API routes of one container.
type Feature interface{ RegisterRoutes(api *httpx.API) }

// Options are what the shell serves.
type Options struct {
	Title    string // of the page
	Log      *slog.Logger
	Features []Feature
	Stop     func() // ends the work that outlives its request; called at least once
}

// Server serves one course.
type Server struct {
	options Options
	token   string
	index   *template.Template
	static  http.Handler
}

// New prepares a server with a fresh token.
func New(o Options) (*Server, error) {
	ui, err := fs.Sub(uiFiles, "ui")
	if err != nil {
		return nil, err
	}

	index, err := template.ParseFS(ui, "index.html")
	if err != nil {
		return nil, err
	}

	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}

	return &Server{options: o, token: hex.EncodeToString(token), index: index, static: http.FileServerFS(ui)}, nil
}

// Handler returns the HTTP handler for a server reachable at listenAddr.
func (s *Server) Handler(listenAddr string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.serveIndex)
	mux.Handle("GET /static/", http.StripPrefix("/static/", s.static))

	api := httpx.NewAPI(mux, s.token, s.options.Log)
	for _, f := range s.options.Features {
		f.RegisterRoutes(api)
	}

	return guardHost(listenAddr, securityHeaders(mux))
}

func (s *Server) serveIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	if err := s.index.Execute(w, map[string]string{"Token": s.token, "Title": s.options.Title}); err != nil {
		s.options.Log.Error("render index", "err", err)
	}
}

// Serve answers requests on ln until ctx ends, then lets the open requests
// finish.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	hs := &http.Server{Handler: s.Handler(ln.Addr().String()), ReadHeaderTimeout: 10 * time.Second}
	hs.RegisterOnShutdown(s.options.Stop) // so that the requests waiting for that work end

	defer s.options.Stop()

	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		<-ctx.Done()

		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		_ = hs.Shutdown(shutdown) // exiting either way
	}()

	if err := hs.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	<-stopped

	return nil
}

// URL is the address a browser opens for a server listening on addr. A server
// on every interface, inside a container, is reached on 127.0.0.1.
func URL(addr net.Addr) string {
	host, port, _ := net.SplitHostPort(addr.String())
	if ip := net.ParseIP(host); ip == nil || ip.IsUnspecified() {
		host = "127.0.0.1"
	}

	if port == "80" {
		return "http://" + strings.TrimSuffix(net.JoinHostPort(host, port), ":80") + "/"
	}

	return "http://" + net.JoinHostPort(host, port) + "/"
}
