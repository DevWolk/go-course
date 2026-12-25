// Package mcp adapts the course and its lessons to tools for an AI assistant.
// They show the lessons and the learner's code, and never the solutions.
package mcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/lessons"
)

// Tools offers the lessons actions that give nothing away.
type Tools struct{ Actions lessons.Actions }

// RegisterTools adds course_list and lesson_get.
func (t Tools) RegisterTools(s *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "course_list",
		Description: "List every chapter and lesson of the course with its ID, kind and whether the learner has done it.",
		Annotations: readOnly,
	}, t.list)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "lesson_get",
		Description: "Read one lesson: its text (Markdown), the learner's current files, and its links. Solutions are not included.",
		Annotations: readOnly,
	}, t.get)
}

// LessonSummary is one row of the course list.
type LessonSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
	Done  bool   `json:"done"`
}

// ChapterSummary groups lesson rows.
type ChapterSummary struct {
	Title   string          `json:"title"`
	Part    string          `json:"part,omitempty"`
	Lessons []LessonSummary `json:"lessons"`
}

// CourseList is the course_list result.
type CourseList struct {
	Title    string           `json:"title"`
	Chapters []ChapterSummary `json:"chapters"`
}

func (t Tools) list(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, CourseList, error) {
	course, err := t.Actions.Outline.Run()
	if err != nil {
		return nil, CourseList{}, err
	}

	out := CourseList{Title: course.Title}

	for _, ch := range course.Chapters {
		cs := ChapterSummary{Title: ch.Title, Part: ch.Part}
		for _, l := range ch.Lessons {
			cs.Lessons = append(cs.Lessons, LessonSummary{ID: l.ID, Title: l.Title, Kind: string(l.Kind), Done: course.Progress[l.ID].Done})
		}

		out.Chapters = append(out.Chapters, cs)
	}

	return nil, out, nil
}

// LessonRef identifies a lesson.
type LessonRef struct {
	ID string `json:"id" jsonschema:"lesson ID such as basics/packages, as listed by course_list"`
}

// Lesson is the lesson_get result.
type Lesson struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	Kind       string         `json:"kind"`
	Expect     string         `json:"expect,omitempty" jsonschema:"set when the starting code does not behave as usual: build-error, tests-pass or tests-build-error"`
	ExitCode   int            `json:"exitCode,omitempty" jsonschema:"the exit status the starting code ends with on purpose"`
	Reason     string         `json:"reason,omitempty" jsonschema:"why expect or exitCode is set"`
	Text       string         `json:"text" jsonschema:"the lesson text in Markdown"`
	Files      []lessons.File `json:"files,omitempty" jsonschema:"the learner's current files; tests and helper packages are read-only"`
	Dir        string         `json:"dir,omitempty" jsonschema:"the lesson's directory on the learner's disk"`
	Done       bool           `json:"done"`
	RealCode   []content.Link `json:"realCode,omitempty"`
	References []content.Link `json:"references,omitempty"`
	Sources    []content.Link `json:"sources,omitempty"`
}

func (t Tools) get(_ context.Context, _ *mcp.CallToolRequest, in LessonRef) (*mcp.CallToolResult, Lesson, error) {
	page, err := t.Actions.Open.Run(in.ID)
	if errors.Is(err, content.ErrNoLesson) {
		return nil, Lesson{}, fmt.Errorf("no lesson %q; call course_list for the IDs", in.ID)
	}

	if err != nil {
		return nil, Lesson{}, err
	}

	return nil, Lesson{
		ID: page.ID, Title: page.Title, Kind: string(page.Kind), Text: page.Body,
		Expect: string(page.Expect), ExitCode: page.ExitCode, Reason: page.Reason,
		Files: page.Files, Dir: page.Dir, Done: page.Done,
		RealCode: page.RealCode, References: page.References, Sources: page.Sources,
	}, nil
}
