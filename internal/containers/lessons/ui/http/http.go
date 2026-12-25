// Package http adapts the course and its lessons to the web API.
package http

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/DevWolk/go-course/internal/containers/lessons"
	"github.com/DevWolk/go-course/internal/ship/httpx"
)

// Handler serves the lessons actions.
type Handler struct{ Actions lessons.Actions }

// RegisterRoutes adds the routes that show the course.
func (h Handler) RegisterRoutes(api *httpx.API) {
	api.Handle("GET /api/course", h.outline)
	api.Handle("GET /api/lessons/{chapter}/{lesson}", h.open)
	api.Handle("GET /api/lessons/{chapter}/{lesson}/solution", h.solution)
	api.Handle("POST /api/lessons/{chapter}/{lesson}/done", h.markRead)
}

func (h Handler) outline(*http.Request) (any, error) { return h.Actions.Outline.Run() }

// markdown is GitHub Flavored Markdown, with table cell alignment as an align
// attribute: the page's Content-Security-Policy drops style attributes.
var markdown = goldmark.New(goldmark.WithExtensions(
	extension.Linkify,
	extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
	extension.Strikethrough,
	extension.TaskList,
))

type pageView struct {
	lessons.Page

	HTML template.HTML `json:"html"`
}

func (h Handler) open(r *http.Request) (any, error) {
	page, err := h.Actions.Open.Run(httpx.LessonID(r))
	if err != nil {
		return nil, err
	}

	var html bytes.Buffer
	if err := markdown.Convert([]byte(page.Body), &html); err != nil {
		return nil, err
	}

	return pageView{Page: page, HTML: template.HTML(html.String())}, nil //nolint:gosec // G203: rendered from the course's own Markdown with raw HTML disabled
}

type solutionFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

func (h Handler) solution(r *http.Request) (any, error) {
	solution, err := h.Actions.Solution.Run(httpx.LessonID(r))
	if err != nil {
		return nil, err
	}

	files := make([]solutionFile, 0, len(solution))
	for _, f := range solution {
		files = append(files, solutionFile{Name: f.Name, Content: string(f.Data)})
	}

	return files, nil
}

func (h Handler) markRead(r *http.Request) (any, error) {
	return map[string]bool{"done": true}, h.Actions.MarkRead.Run(httpx.LessonID(r))
}
