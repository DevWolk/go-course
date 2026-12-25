package contracts_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/DevWolk/go-course/internal/app"
	lessonsmcp "github.com/DevWolk/go-course/internal/containers/lessons/ui/mcp"
)

func session(t *testing.T) (*mcp.ClientSession, *app.App) {
	t.Helper()

	a := openCourse(t, `["add"]`, addFiles())

	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	server := a.MCP("test")

	ss, err := server.Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = ss.Close() })

	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = cs.Close() })

	return cs, a
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) *mcp.CallToolResult {
	t.Helper()

	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}

	if out != nil && !res.IsError {
		data, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}

		if err := json.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
	}

	return res
}

func TestToolsAndInstructions(t *testing.T) {
	t.Parallel()

	cs, _ := session(t)

	if !strings.Contains(cs.InitializeResult().Instructions, "Do not write the full solution") {
		t.Fatalf("instructions = %q", cs.InitializeResult().Instructions)
	}

	tools, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}

	var names []string

	for _, tool := range tools.Tools {
		names = append(names, tool.Name)

		if strings.Contains(strings.ToLower(tool.Name), "solution") || strings.Contains(strings.ToLower(tool.Name), "write") {
			t.Errorf("tool %s would give away or change the learner's work", tool.Name)
		}
	}

	if got := strings.Join(names, ","); got != "course_list,lesson_check,lesson_get,lesson_run" {
		t.Fatalf("tools = %s", got)
	}
}

func TestLessonGetShowsTheLearnersCodeButNoSolution(t *testing.T) {
	t.Parallel()

	cs, _ := session(t)

	var lesson lessonsmcp.Lesson

	res := call(t, cs, "lesson_get", map[string]any{"id": exercise}, &lesson)
	if res.IsError {
		t.Fatalf("lesson_get failed: %+v", res.Content)
	}

	if lesson.Text != "Write Add.\n" || len(lesson.Files) != 2 || !lesson.Files[0].Editable {
		t.Fatalf("lesson = %+v", lesson)
	}

	data, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(data), "return a + b") {
		t.Fatal("lesson_get leaked the solution")
	}
}

func TestLessonCheckReportsTestsAndProgress(t *testing.T) {
	t.Parallel()

	cs, a := session(t)

	var out struct {
		Passed bool `json:"passed"`
		Done   bool `json:"done"`
		Tests  []struct {
			Name   string `json:"name"`
			Passed bool   `json:"passed"`
			Output string `json:"output"`
		} `json:"tests"`
	}

	call(t, cs, "lesson_check", map[string]any{"id": exercise}, &out)

	if out.Passed || len(out.Tests) != 1 || !strings.Contains(out.Tests[0].Output, "Add(2, 3) = 0, want 5") {
		t.Fatalf("starting code: %+v", out)
	}

	if _, err := a.Workspace.Save.Run(exercise, "main.go", []byte(solved), ""); err != nil {
		t.Fatal(err)
	}

	call(t, cs, "lesson_check", map[string]any{"id": exercise}, &out)

	if !out.Passed || !out.Done {
		t.Fatalf("solved code: %+v", out)
	}

	var list lessonsmcp.CourseList

	call(t, cs, "course_list", nil, &list)

	if !list.Chapters[0].Lessons[0].Done {
		t.Fatalf("course_list = %+v, want the exercise done", list)
	}
}

func TestUnknownLessonIsAToolError(t *testing.T) {
	t.Parallel()

	cs, _ := session(t)

	res := call(t, cs, "lesson_run", map[string]any{"id": "intro/missing"}, nil)
	if !res.IsError {
		t.Fatal("want a tool error for an unknown lesson")
	}

	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, "course_list") {
		t.Fatalf("error = %+v, want text pointing to course_list", res.Content[0])
	}
}
