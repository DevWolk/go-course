// Package mcp adapts running and checking a lesson to tools for an AI
// assistant.
package mcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/practice"
)

// Tools offers the practice actions.
type Tools struct{ Actions practice.Actions }

// RegisterTools adds lesson_run and lesson_check.
func (t Tools) RegisterTools(s *mcp.Server) {
	closed := false
	annotations := &mcp.ToolAnnotations{IdempotentHint: true, DestructiveHint: &closed, OpenWorldHint: &closed}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lesson_run",
		Description: "Run the learner's current code for a lesson with go run and return the output. Running an example marks it done.",
		Annotations: annotations,
	}, tool(t.Actions.Run.Run))
	mcp.AddTool(s, &mcp.Tool{
		Name:        "lesson_check",
		Description: "Run an exercise's tests against the learner's current code and return each test's result. Passing tests mark the exercise done.",
		Annotations: annotations,
	}, tool(t.Actions.Check.Run))
}

// LessonRef identifies a lesson.
type LessonRef struct {
	ID string `json:"id" jsonschema:"lesson ID such as basics/packages, as listed by course_list"`
}

func tool(run func(context.Context, string) (practice.Outcome, error)) mcp.ToolHandlerFor[LessonRef, practice.Outcome] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in LessonRef) (*mcp.CallToolResult, practice.Outcome, error) {
		out, err := run(ctx, in.ID)
		if errors.Is(err, content.ErrNoLesson) {
			err = fmt.Errorf("no lesson %q; call course_list for the IDs", in.ID)
		}

		return nil, out, err
	}
}
