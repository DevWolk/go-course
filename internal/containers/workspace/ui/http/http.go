// Package http adapts the learner's files to the web API.
package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/DevWolk/go-course/internal/containers/workspace"
	"github.com/DevWolk/go-course/internal/ship/httpx"
)

const (
	maxFileBytes = 256 << 10
	changed      = "the file changed on disk; the editor now shows that version"
)

// Handler serves the workspace actions.
type Handler struct{ Actions workspace.Actions }

// RegisterRoutes adds the routes that change the learner's files.
func (h Handler) RegisterRoutes(api *httpx.API) {
	api.Handle("PUT /api/lessons/{chapter}/{lesson}/files/{name}", h.save)
	api.Handle("POST /api/lessons/{chapter}/{lesson}/reset", h.reset)
	api.Handle("POST /api/format", h.format)
}

func (h Handler) save(r *http.Request) (any, error) {
	data, err := httpx.ReadBody(r, maxFileBytes)
	if err != nil {
		return nil, err
	}

	// If-Match names the version the page loaded; a file changed on disk
	// since then, in the learner's own editor, is not overwritten.
	version, err := h.Actions.Save.Run(httpx.LessonID(r), r.PathValue("name"), data, strings.Trim(r.Header.Get("If-Match"), `"`))

	if conflict, ok := errors.AsType[*workspace.ConflictError](err); ok {
		return nil, &httpx.Error{Status: http.StatusPreconditionFailed, Body: map[string]string{
			"error": changed, "content": conflict.Content, "version": conflict.Version,
		}}
	}

	return map[string]string{"version": version}, err
}

func (h Handler) reset(r *http.Request) (any, error) {
	return h.Actions.Reset.Run(httpx.LessonID(r))
}

func (h Handler) format(r *http.Request) (any, error) {
	src, err := httpx.ReadBody(r, maxFileBytes)
	if err != nil {
		return nil, err
	}

	out, err := h.Actions.Format.Run(src)
	if err != nil {
		return nil, httpx.NewError(http.StatusUnprocessableEntity, err.Error())
	}

	return map[string]string{"content": string(out)}, nil
}
