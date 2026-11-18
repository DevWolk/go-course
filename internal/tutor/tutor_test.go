package tutor_test

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/tutor"
	"github.com/DevWolk/go-course/internal/workspace"
)

const solved = "package main\n\nfunc Add(a, b int) int { return a + b }\n\nfunc main() {}\n"

func session(t *testing.T) (*mcp.ClientSession, *workspace.Store, *content.Course) {
	t.Helper()

	c, err := content.Load(fstest.MapFS{
		"course.json":                       {Data: []byte(`{"title":"Test course"}`)},
		"01-intro/chapter.json":             {Data: []byte(`{"title":"Intro"}`)},
		"01-intro/01-add/lesson.json":       {Data: []byte(`{"title":"Add","kind":"exercise"}`)},
		"01-intro/01-add/lesson.md":         {Data: []byte("Write Add.\n")},
		"01-intro/01-add/code/main.go":      {Data: []byte("package main\n\nfunc Add(a, b int) int { return 0 }\n\nfunc main() {}\n")},
		"01-intro/01-add/code/main_test.go": {Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif got := Add(2, 3); got != 5 {\n\t\tt.Fatalf(\"Add(2, 3) = %d, want 5\", got)\n\t}\n}\n")},
		"01-intro/01-add/solution/main.go":  {Data: []byte(solved)},
	})
	if err != nil {
		t.Fatal(err)
	}

	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	server := tutor.New(c, store, runner.Runner{}).Server("test")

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

	return cs, store, c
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

	cs, _, _ := session(t)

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

	cs, _, _ := session(t)

	var lesson tutor.Lesson

	res := call(t, cs, "lesson_get", map[string]any{"id": "intro/add"}, &lesson)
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

	cs, store, c := session(t)

	var out struct {
		Passed bool `json:"passed"`
		Done   bool `json:"done"`
		Tests  []struct {
			Name   string `json:"name"`
			Passed bool   `json:"passed"`
			Output string `json:"output"`
		} `json:"tests"`
	}

	call(t, cs, "lesson_check", map[string]any{"id": "intro/add"}, &out)

	if out.Passed || len(out.Tests) != 1 || !strings.Contains(out.Tests[0].Output, "Add(2, 3) = 0, want 5") {
		t.Fatalf("starting code: %+v", out)
	}

	l, _ := c.Lesson("intro/add")
	if err := store.Save(l, "main.go", []byte(solved)); err != nil {
		t.Fatal(err)
	}

	call(t, cs, "lesson_check", map[string]any{"id": "intro/add"}, &out)

	if !out.Passed || !out.Done {
		t.Fatalf("solved code: %+v", out)
	}

	var list tutor.CourseList

	call(t, cs, "course_list", nil, &list)

	if !list.Chapters[0].Lessons[0].Done {
		t.Fatalf("course_list = %+v, want the exercise done", list)
	}
}

func TestUnknownLessonIsAToolError(t *testing.T) {
	t.Parallel()

	cs, _, _ := session(t)

	res := call(t, cs, "lesson_run", map[string]any{"id": "intro/missing"}, nil)
	if !res.IsError {
		t.Fatal("want a tool error for an unknown lesson")
	}

	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, "course_list") {
		t.Fatalf("error = %+v, want text pointing to course_list", res.Content[0])
	}
}
