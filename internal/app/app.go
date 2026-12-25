// Package app builds the course for one process: it loads the content, opens
// the learner's files, and hands each container's actions to its adapters for
// the web and for AI assistants. Package cli does so for the terminal.
package app

import (
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/lessons"
	lessonshttp "github.com/DevWolk/go-course/internal/containers/lessons/ui/http"
	lessonsmcp "github.com/DevWolk/go-course/internal/containers/lessons/ui/mcp"
	"github.com/DevWolk/go-course/internal/containers/practice"
	practicehttp "github.com/DevWolk/go-course/internal/containers/practice/ui/http"
	practicemcp "github.com/DevWolk/go-course/internal/containers/practice/ui/mcp"
	"github.com/DevWolk/go-course/internal/containers/progress"
	"github.com/DevWolk/go-course/internal/containers/workspace"
	workspacehttp "github.com/DevWolk/go-course/internal/containers/workspace/ui/http"
	"github.com/DevWolk/go-course/internal/ship/runner"
	"github.com/DevWolk/go-course/internal/ship/web"
)

// App is the course and one learner's work on it.
type App struct {
	Lessons   lessons.Actions
	Workspace workspace.Actions
	Practice  practice.Actions

	title string
}

// Open returns the shipped course with the learner's work in the directory
// root.
func Open(root string) (*App, error) {
	c, err := content.Load(course.Content())
	if err != nil {
		return nil, fmt.Errorf("course content: %w", err)
	}

	return New(c, root, runner.Runner{})
}

// New returns the course c with the learner's work in the directory root.
func New(c *content.Course, root string, r runner.Runner) (*App, error) {
	files, err := workspace.Open(root)
	if err != nil {
		return nil, err
	}

	done, err := progress.Open(root)
	if err != nil {
		return nil, err
	}

	return &App{
		Lessons:   lessons.New(c, files, done),
		Workspace: workspace.New(c, files),
		Practice:  practice.New(c, files, done, r),
		title:     c.Title,
	}, nil
}

// Web returns the web UI and its API.
func (a *App) Web(log *slog.Logger) (*web.Server, error) {
	queue := practice.NewQueue()

	return web.New(web.Options{
		Title: a.title,
		Log:   log,
		Stop:  queue.Close,
		Features: []web.Feature{
			lessonshttp.Handler{Actions: a.Lessons},
			workspacehttp.Handler{Actions: a.Workspace},
			practicehttp.Handler{Actions: a.Practice.Through(queue)},
		},
	})
}

// instructions tell the assistant how to tutor.
const instructions = `You are tutoring a learner through an interactive Go course.
The learner edits the code; you read it with lesson_get and run it with lesson_run or lesson_check.
Explain errors and test failures, ask guiding questions and give hints one step at a time.
Do not write the full solution unless the learner explicitly asks for it.
Point to the lesson text, the "In real code" links and the references when they help.`

// MCP returns the server that lets an AI assistant follow the learner. It
// reads lessons and the learner's code and runs checks, but it has no tool
// that writes the learner's files or reveals a solution.
func (a *App) MCP(version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "gocourse", Version: version}, &mcp.ServerOptions{Instructions: instructions})

	lessonsmcp.Tools{Actions: a.Lessons}.RegisterTools(s)
	practicemcp.Tools{Actions: a.Practice}.RegisterTools(s)

	return s
}
