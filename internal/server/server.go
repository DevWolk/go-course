// Package server is the local web UI and its JSON API.
//
// The API runs code on the learner's machine, so every request must come to
// a loopback host name (no DNS rebinding) and every API request must carry the
// per-process token that only the served page can read (no cross-site use).
package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"go/format"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/practice"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/workspace"
)

//go:embed ui
var uiFiles embed.FS

const (
	tokenHeader  = "X-Course-Token"
	maxFileBytes = 256 << 10
	maxRuns      = 2
)

// Server serves one course from one workspace.
type Server struct {
	course *content.Course
	store  *workspace.Store
	runner runner.Runner
	log    *slog.Logger
	token  string
	index  *template.Template
	static http.Handler
	html   map[string]template.HTML
	runs   chan struct{}
	busy   sync.Map // lesson ID -> struct{} while it runs

	// Lesson code does not stop with its request, so that a run finishes
	// and reports even if the tab reloads; closing stops it.
	closing chan struct{}
	mu      sync.Mutex
	closed  bool
	running sync.WaitGroup
}

// New prepares a server. Lesson bodies are rendered once here.
func New(c *content.Course, store *workspace.Store, r runner.Runner, log *slog.Logger) (*Server, error) {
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

	// GitHub Flavored Markdown, with table cell alignment as an align
	// attribute: the page's Content-Security-Policy drops style attributes.
	md := goldmark.New(goldmark.WithExtensions(
		extension.Linkify,
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
		extension.Strikethrough,
		extension.TaskList,
	))
	html := map[string]template.HTML{}

	for _, l := range c.Lessons() {
		var buf bytes.Buffer
		if err := md.Convert([]byte(l.Body), &buf); err != nil {
			return nil, err
		}

		html[l.ID] = template.HTML(buf.String()) //nolint:gosec // G203: rendered from the course's own Markdown with raw HTML disabled
	}

	return &Server{
		course:  c,
		store:   store,
		runner:  r,
		log:     log,
		token:   hex.EncodeToString(token),
		index:   index,
		static:  http.FileServerFS(ui),
		html:    html,
		runs:    make(chan struct{}, maxRuns),
		closing: make(chan struct{}),
	}, nil
}

// Close stops the lesson code that is running, waits for it to end and
// refuses further runs. It is safe to call more than once.
func (s *Server) Close() {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.closing)
	}
	s.mu.Unlock()

	s.running.Wait()
}

// begin registers a run, or reports that the server is closing.
func (s *Server) begin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return false
	}

	s.running.Add(1)

	return true
}

// Handler returns the HTTP handler for a server reachable at listenAddr.
func (s *Server) Handler(listenAddr string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.serveIndex)
	mux.Handle("GET /static/", http.StripPrefix("/static/", s.static))
	mux.HandleFunc("GET /api/course", s.api(s.getCourse))
	mux.HandleFunc("GET /api/lessons/{chapter}/{lesson}", s.api(s.getLesson))
	mux.HandleFunc("PUT /api/lessons/{chapter}/{lesson}/files/{name}", s.api(s.putFile))
	mux.HandleFunc("POST /api/lessons/{chapter}/{lesson}/run", s.api(s.run))
	mux.HandleFunc("POST /api/lessons/{chapter}/{lesson}/check", s.api(s.check))
	mux.HandleFunc("POST /api/lessons/{chapter}/{lesson}/reset", s.api(s.reset))
	mux.HandleFunc("POST /api/lessons/{chapter}/{lesson}/done", s.api(s.done))
	mux.HandleFunc("GET /api/lessons/{chapter}/{lesson}/solution", s.api(s.solution))
	mux.HandleFunc("POST /api/format", s.api(s.format))

	return guardHost(listenAddr, securityHeaders(mux))
}

// guardHost rejects requests whose Host is not a loopback name of the port
// the server listens on, which defeats DNS rebinding.
func guardHost(listenAddr string, next http.Handler) http.Handler {
	host, port, _ := net.SplitHostPort(listenAddr)

	names := []string{"127.0.0.1", "localhost", "[::1]"}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		names = append(names, strings.TrimSuffix(net.JoinHostPort(ip.String(), port), ":"+port))
	}

	allowed := map[string]bool{}

	for _, name := range names {
		allowed[name+":"+port] = true
		if port == "80" {
			allowed[name] = true // browsers leave out the default port
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed[strings.ToLower(r.Host)] {
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) serveIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	if err := s.index.Execute(w, map[string]string{"Token": s.token, "Title": s.course.Title}); err != nil {
		s.log.Error("render index", "err", err)
	}
}

type apiFunc func(w http.ResponseWriter, r *http.Request) (any, error)

type httpError struct {
	status int
	msg    string
	body   any // the JSON body, when it says more than msg
}

func (e *httpError) Error() string { return e.msg }

func errStatus(status int, msg string) error { return &httpError{status: status, msg: msg} }

// api checks the token and same-origin fetch metadata, then writes the
// handler's value or error as JSON.
func (s *Server) api(f apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
			writeJSON(w, http.StatusForbidden, errorBody("cross-site request"))
			return
		}

		if subtle.ConstantTimeCompare([]byte(r.Header.Get(tokenHeader)), []byte(s.token)) != 1 {
			writeJSON(w, http.StatusForbidden, errorBody("missing or wrong token; reload the page"))
			return
		}

		v, err := f(w, r)

		var he *httpError

		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, v)
		case errors.As(err, &he) && he.body != nil:
			writeJSON(w, he.status, he.body)
		case errors.As(err, &he):
			writeJSON(w, he.status, errorBody(he.msg))
		default:
			s.log.Error("api", "path", r.URL.Path, "err", err)
			writeJSON(w, http.StatusInternalServerError, errorBody(err.Error()))
		}
	}
}

func errorBody(msg string) map[string]string { return map[string]string{"error": msg} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client may have gone away
}

func (s *Server) lesson(r *http.Request) (*content.Lesson, error) {
	l, ok := s.course.Lesson(r.PathValue("chapter") + "/" + r.PathValue("lesson"))
	if !ok {
		return nil, errStatus(http.StatusNotFound, "no such lesson")
	}

	return l, nil
}

type courseView struct {
	Title    string                      `json:"title"`
	Chapters []*content.Chapter          `json:"chapters"`
	Progress map[string]workspace.Status `json:"progress"`
	GoMod    string                      `json:"goMod"`
}

func (s *Server) getCourse(_ http.ResponseWriter, _ *http.Request) (any, error) {
	p, err := s.store.Progress()
	if err != nil {
		return nil, err
	}

	return courseView{Title: s.course.Title, Chapters: s.course.Chapters, Progress: p, GoMod: workspace.GoMod()}, nil
}

type lessonRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type lessonView struct {
	*content.Lesson

	HTML        template.HTML         `json:"html"`
	Files       []workspace.FileState `json:"files"`
	Dir         string                `json:"dir,omitempty"`
	HasSolution bool                  `json:"hasSolution"`
	Done        bool                  `json:"done"`
	Prev        *lessonRef            `json:"prev,omitempty"`
	Next        *lessonRef            `json:"next,omitempty"`
}

func (s *Server) getLesson(_ http.ResponseWriter, r *http.Request) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	v := lessonView{Lesson: l, HTML: s.html[l.ID], HasSolution: len(l.Solution) > 0}

	if l.HasCode() {
		if v.Files, err = s.store.Files(l); err != nil {
			return nil, err
		}

		v.Dir = s.store.Dir(l)
	}

	p, err := s.store.Progress()
	if err != nil {
		return nil, err
	}

	v.Done = p[l.ID].Done
	prev, next := s.course.Neighbours(l.ID)

	if prev != nil {
		v.Prev = &lessonRef{ID: prev.ID, Title: prev.Title}
	}

	if next != nil {
		v.Next = &lessonRef{ID: next.ID, Title: next.Title}
	}

	return v, nil
}

func (s *Server) putFile(_ http.ResponseWriter, r *http.Request) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	data, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxFileBytes))
	if err != nil {
		return nil, errStatus(http.StatusRequestEntityTooLarge, "file is too large")
	}

	// If-Match names the version the page loaded; a file changed on disk
	// since then, in the learner's own editor, is not overwritten.
	version, err := s.store.SaveIf(l, r.PathValue("name"), data, strings.Trim(r.Header.Get("If-Match"), `"`))

	var conflict *workspace.ConflictError

	switch {
	case errors.Is(err, workspace.ErrReadOnly):
		return nil, errStatus(http.StatusForbidden, err.Error())
	case errors.As(err, &conflict):
		return nil, &httpError{status: http.StatusPreconditionFailed, msg: "the file changed on disk; the editor now shows that version", body: map[string]string{
			"error": "the file changed on disk; the editor now shows that version", "content": conflict.Content, "version": conflict.Version,
		}}
	case err != nil:
		return nil, err
	}

	return map[string]string{"version": version}, nil
}

func (s *Server) run(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.execute(r, false)
}

func (s *Server) check(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.execute(r, true)
}

func (s *Server) execute(r *http.Request, test bool) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	if _, running := s.busy.LoadOrStore(l.ID, struct{}{}); running {
		return nil, errStatus(http.StatusConflict, "this lesson is already running")
	}
	defer s.busy.Delete(l.ID)

	select {
	case s.runs <- struct{}{}:
		defer func() { <-s.runs }()
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}

	if !s.begin() {
		return nil, errStatus(http.StatusServiceUnavailable, "the course server is stopping")
	}
	defer s.running.Done()

	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	defer cancel()

	go func() {
		select {
		case <-s.closing:
			cancel()
		case <-ctx.Done():
		}
	}()

	out, err := practice.Do(ctx, s.store, s.runner, l, test)
	if errors.Is(err, practice.ErrNoCode) || errors.Is(err, practice.ErrNotExercise) {
		return nil, errStatus(http.StatusBadRequest, err.Error())
	}

	return out, err
}

func (s *Server) reset(_ http.ResponseWriter, r *http.Request) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	if err := s.store.Reset(l); err != nil {
		return nil, err
	}

	return s.store.Files(l)
}

// done marks a text lesson as read; code lessons complete by running.
func (s *Server) done(_ http.ResponseWriter, r *http.Request) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	if l.Kind != content.KindText {
		return nil, errStatus(http.StatusBadRequest, "run or check the code to complete this lesson")
	}

	return map[string]bool{"done": true}, s.store.MarkDone(l.ID, time.Now())
}

type solutionFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

func (s *Server) solution(_ http.ResponseWriter, r *http.Request) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	if len(l.Solution) == 0 {
		return nil, errStatus(http.StatusNotFound, "this lesson has no solution")
	}

	files := make([]solutionFile, 0, len(l.Solution))
	for _, f := range l.Solution {
		files = append(files, solutionFile{Name: f.Name, Content: string(f.Data)})
	}

	return files, nil
}

func (s *Server) format(_ http.ResponseWriter, r *http.Request) (any, error) {
	src, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxFileBytes))
	if err != nil {
		return nil, errStatus(http.StatusRequestEntityTooLarge, "file is too large")
	}

	out, err := format.Source(src)
	if err != nil {
		return nil, errStatus(http.StatusUnprocessableEntity, err.Error())
	}

	return map[string]string{"content": string(out)}, nil
}
