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

	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	html := map[string]template.HTML{}

	for _, l := range c.Lessons() {
		var buf bytes.Buffer
		if err := md.Convert([]byte(l.Body), &buf); err != nil {
			return nil, err
		}

		html[l.ID] = template.HTML(buf.String()) //nolint:gosec // G203: rendered from the course's own Markdown with raw HTML disabled
	}

	return &Server{
		course: c,
		store:  store,
		runner: r,
		log:    log,
		token:  hex.EncodeToString(token),
		index:  index,
		static: http.FileServerFS(ui),
		html:   html,
		runs:   make(chan struct{}, maxRuns),
	}, nil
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

// guardHost rejects requests whose Host is not the loopback address the
// server listens on, which defeats DNS rebinding.
func guardHost(listenAddr string, next http.Handler) http.Handler {
	_, port, _ := net.SplitHostPort(listenAddr)
	allowed := map[string]bool{
		"127.0.0.1:" + port: true,
		"localhost:" + port: true,
		"[::1]:" + port:     true,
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
}

func (s *Server) getCourse(_ http.ResponseWriter, _ *http.Request) (any, error) {
	p, err := s.store.Progress()
	if err != nil {
		return nil, err
	}

	return courseView{Title: s.course.Title, Chapters: s.course.Chapters, Progress: p}, nil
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

	if err := s.store.Save(l, r.PathValue("name"), data); errors.Is(err, workspace.ErrReadOnly) {
		return nil, errStatus(http.StatusForbidden, err.Error())
	} else if err != nil {
		return nil, err
	}

	return map[string]bool{"saved": true}, nil
}

func (s *Server) run(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.execute(r, false)
}

func (s *Server) check(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.execute(r, true)
}

type runView struct {
	runner.Result

	Done bool `json:"done"`
}

func (s *Server) execute(r *http.Request, test bool) (any, error) {
	l, err := s.lesson(r)
	if err != nil {
		return nil, err
	}

	if !l.HasCode() || (test && l.Kind != content.KindExercise) {
		return nil, errStatus(http.StatusBadRequest, "this lesson has nothing to "+map[bool]string{false: "run", true: "check"}[test])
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

	return s.runLesson(context.WithoutCancel(r.Context()), l, test) // finish and report even if the tab reloads
}

func (s *Server) runLesson(ctx context.Context, l *content.Lesson, test bool) (runView, error) {
	dir, err := s.store.Prepare(l)
	if err != nil {
		return runView{}, err
	}

	run := s.runner.Run
	if test {
		run = s.runner.Test
	}

	res, err := run(ctx, dir)
	if err != nil {
		return runView{}, err
	}

	v := runView{Result: res}

	// Examples are done once run: some fail or never end on purpose.
	if (test && res.Passed) || (!test && l.Kind == content.KindExample) {
		if err := s.store.MarkDone(l.ID, time.Now()); err != nil {
			return runView{}, err
		}

		v.Done = true
	}

	return v, nil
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
