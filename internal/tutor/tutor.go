// Package tutor is the course's MCP server: it lets an AI assistant follow
// the learner through the course. It reads lessons and the learner's code and
// runs checks, but it never writes the learner's files and never reveals
// solutions.
package tutor

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/practice"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/workspace"
)

// Instructions tell the assistant how to tutor.
const Instructions = `You are tutoring a learner through an interactive Go course.
The learner edits the code; you read it with lesson_get and run it with lesson_run or lesson_check.
Explain errors and test failures, ask guiding questions and give hints one step at a time.
Do not write the full solution unless the learner explicitly asks for it.
Point to the lesson text, the "In real code" links and the references when they help.`

// Tutor serves one course and workspace.
type Tutor struct {
	course *content.Course
	store  *workspace.Store
	runner runner.Runner
}

// New returns a tutor for the course and the learner's workspace.
func New(c *content.Course, store *workspace.Store, r runner.Runner) *Tutor {
	return &Tutor{course: c, store: store, runner: r}
}

// Server builds the MCP server with the tutor's tools.
func (t *Tutor) Server(version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "gocourse", Version: version}, &mcp.ServerOptions{Instructions: Instructions})

	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	closed := false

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
	mcp.AddTool(s, &mcp.Tool{
		Name:        "lesson_run",
		Description: "Run the learner's current code for a lesson with go run and return the output. Running an example marks it done.",
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true, DestructiveHint: &closed, OpenWorldHint: &closed},
	}, t.run)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "lesson_check",
		Description: "Run an exercise's tests against the learner's current code and return each test's result. Passing tests mark the exercise done.",
		Annotations: &mcp.ToolAnnotations{IdempotentHint: true, DestructiveHint: &closed, OpenWorldHint: &closed},
	}, t.check)

	return s
}

// LessonRef identifies a lesson.
type LessonRef struct {
	ID string `json:"id" jsonschema:"lesson ID such as basics/packages, as listed by course_list"`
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

func (t *Tutor) list(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, CourseList, error) {
	p, err := t.store.Progress()
	if err != nil {
		return nil, CourseList{}, err
	}

	out := CourseList{Title: t.course.Title}

	for _, ch := range t.course.Chapters {
		cs := ChapterSummary{Title: ch.Title, Part: ch.Part}
		for _, l := range ch.Lessons {
			cs.Lessons = append(cs.Lessons, LessonSummary{ID: l.ID, Title: l.Title, Kind: string(l.Kind), Done: p[l.ID].Done})
		}

		out.Chapters = append(out.Chapters, cs)
	}

	return nil, out, nil
}

// Lesson is the lesson_get result.
type Lesson struct {
	ID         string                `json:"id"`
	Title      string                `json:"title"`
	Kind       string                `json:"kind"`
	Expect     string                `json:"expect,omitempty" jsonschema:"set when the starting code does not behave as usual: build-error, tests-pass or tests-build-error"`
	ExitCode   int                   `json:"exitCode,omitempty" jsonschema:"the exit status the starting code ends with on purpose"`
	Reason     string                `json:"reason,omitempty" jsonschema:"why expect or exitCode is set"`
	Text       string                `json:"text" jsonschema:"the lesson text in Markdown"`
	Files      []workspace.FileState `json:"files,omitempty" jsonschema:"the learner's current files; tests and helper packages are read-only"`
	Dir        string                `json:"dir,omitempty" jsonschema:"the lesson's directory on the learner's disk"`
	Done       bool                  `json:"done"`
	RealCode   []content.Link        `json:"realCode,omitempty"`
	References []content.Link        `json:"references,omitempty"`
	Sources    []content.Link        `json:"sources,omitempty"`
}

func (t *Tutor) get(_ context.Context, _ *mcp.CallToolRequest, in LessonRef) (*mcp.CallToolResult, Lesson, error) {
	l, err := t.lesson(in.ID)
	if err != nil {
		return nil, Lesson{}, err
	}

	out := Lesson{
		ID: l.ID, Title: l.Title, Kind: string(l.Kind), Text: l.Body,
		Expect: string(l.Expect), ExitCode: l.ExitCode, Reason: l.Reason,
		RealCode: l.RealCode, References: l.References, Sources: l.Sources,
	}

	if l.HasCode() {
		if out.Files, err = t.store.Files(l); err != nil {
			return nil, Lesson{}, err
		}

		out.Dir = t.store.Dir(l)
	}

	p, err := t.store.Progress()
	if err != nil {
		return nil, Lesson{}, err
	}

	out.Done = p[l.ID].Done

	return nil, out, nil
}

func (t *Tutor) run(ctx context.Context, _ *mcp.CallToolRequest, in LessonRef) (*mcp.CallToolResult, practice.Outcome, error) {
	return t.do(ctx, in.ID, false)
}

func (t *Tutor) check(ctx context.Context, _ *mcp.CallToolRequest, in LessonRef) (*mcp.CallToolResult, practice.Outcome, error) {
	return t.do(ctx, in.ID, true)
}

func (t *Tutor) do(ctx context.Context, id string, check bool) (*mcp.CallToolResult, practice.Outcome, error) {
	l, err := t.lesson(id)
	if err != nil {
		return nil, practice.Outcome{}, err
	}

	out, err := practice.Do(ctx, t.store, t.runner, l, check)

	return nil, out, err
}

func (t *Tutor) lesson(id string) (*content.Lesson, error) {
	l, ok := t.course.Lesson(id)
	if !ok {
		return nil, fmt.Errorf("no lesson %q; call course_list for the IDs", id)
	}

	return l, nil
}
