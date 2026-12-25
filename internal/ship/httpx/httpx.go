// Package httpx is what the HTTP adapters of the containers share: routes
// behind the checks every API request must pass, and answers in JSON.
package httpx

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/DevWolk/go-course/internal/ship/fault"
)

const tokenHeader = "X-Course-Token"

// Handler returns the value to send as JSON, or an error.
type Handler func(r *http.Request) (any, error)

// API registers handlers on a mux. The adapters get an API and never the mux
// itself, so no route of theirs can miss the checks.
type API struct {
	mux   *http.ServeMux
	token string
	log   *slog.Logger
}

// NewAPI returns an API whose requests must carry the token.
func NewAPI(mux *http.ServeMux, token string, log *slog.Logger) *API {
	return &API{mux: mux, token: token, log: log}
}

// Handle registers f for a pattern of http.ServeMux.
func (a *API) Handle(pattern string, f Handler) {
	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
			writeJSON(w, http.StatusForbidden, errorBody("cross-site request"))
			return
		}

		if subtle.ConstantTimeCompare([]byte(r.Header.Get(tokenHeader)), []byte(a.token)) != 1 {
			writeJSON(w, http.StatusForbidden, errorBody("missing or wrong token; reload the page"))
			return
		}

		v, err := f(r)
		if err != nil {
			a.fail(w, r, err)
			return
		}

		writeJSON(w, http.StatusOK, v)
	})
}

func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
	if e, ok := errors.AsType[*Error](err); ok {
		writeJSON(w, e.Status, e.Body)
		return
	}

	status := statusOf(err)
	if status == http.StatusInternalServerError {
		a.log.Error("api", "path", r.URL.Path, "err", err)
	}

	writeJSON(w, status, errorBody(err.Error()))
}

// statusOf maps the kinds of errors to HTTP. An adapter returns an Error itself
// where HTTP has a status of its own for one case.
func statusOf(err error) int {
	switch fault.KindOf(err) {
	case fault.Invalid:
		return http.StatusBadRequest
	case fault.NotFound:
		return http.StatusNotFound
	case fault.Forbidden:
		return http.StatusForbidden
	case fault.Conflict:
		return http.StatusConflict
	case fault.Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// Error is an answer that HTTP has its own status for, or that says more than
// a message.
type Error struct {
	Status int
	Body   any // sent as JSON; the page shows its "error" field
}

// NewError returns an Error with a message only.
func NewError(status int, text string) *Error { return &Error{Status: status, Body: errorBody(text)} }

func (e *Error) Error() string { return http.StatusText(e.Status) }

// LessonID returns the lesson a route is about: every route of a lesson has
// {chapter}/{lesson} in its pattern.
func LessonID(r *http.Request) string { return r.PathValue("chapter") + "/" + r.PathValue("lesson") }

// ReadBody reads a request body of at most limit bytes.
func ReadBody(r *http.Request, limit int64) ([]byte, error) {
	data, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, limit))
	if err != nil {
		return nil, NewError(http.StatusRequestEntityTooLarge, "file is too large")
	}

	return data, nil
}

func errorBody(text string) map[string]string { return map[string]string{"error": text} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client may have gone away
}
