// Package http adapts running and checking a lesson to the web API.
package http

import (
	"net/http"

	"github.com/DevWolk/go-course/internal/containers/practice"
	"github.com/DevWolk/go-course/internal/ship/httpx"
)

// Handler serves the practice actions. A browser can send many requests at
// once, so the actions should go through a practice.Queue.
type Handler struct{ Actions practice.Actions }

// RegisterRoutes adds the routes that execute the learner's code.
func (h Handler) RegisterRoutes(api *httpx.API) {
	api.Handle("POST /api/lessons/{chapter}/{lesson}/run", func(r *http.Request) (any, error) {
		return h.Actions.Run.Run(r.Context(), httpx.LessonID(r))
	})
	api.Handle("POST /api/lessons/{chapter}/{lesson}/check", func(r *http.Request) (any, error) {
		return h.Actions.Check.Run(r.Context(), httpx.LessonID(r))
	})
}
