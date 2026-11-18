package server_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/DevWolk/go-course/internal/content"
	"github.com/DevWolk/go-course/internal/runner"
	"github.com/DevWolk/go-course/internal/server"
	"github.com/DevWolk/go-course/internal/workspace"
)

const (
	listen      = "127.0.0.1:3999"
	tokenHeader = "X-Course-Token"
)

type harness struct {
	handler http.Handler
	token   string
}

func newHarness(t *testing.T) harness {
	t.Helper()

	c, err := content.Load(fstest.MapFS{
		"course.json":                       {Data: []byte(`{"title":"Test course"}`)},
		"01-intro/chapter.json":             {Data: []byte(`{"title":"Intro"}`)},
		"01-intro/01-hello/lesson.json":     {Data: []byte(`{"title":"Hello","kind":"example"}`)},
		"01-intro/01-hello/lesson.md":       {Data: []byte("Say *hello*.\n\n<script>alert(1)</script>\n")},
		"01-intro/01-hello/code/main.go":    {Data: []byte("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hello\") }\n")},
		"01-intro/02-add/lesson.json":       {Data: []byte(`{"title":"Add","kind":"exercise"}`)},
		"01-intro/02-add/lesson.md":         {Data: []byte("Write Add.\n")},
		"01-intro/02-add/code/main.go":      {Data: []byte("package main\n\nfunc Add(a, b int) int { return 0 }\n\nfunc main() {}\n")},
		"01-intro/02-add/code/main_test.go": {Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"Add(2, 3) != 5\")\n\t}\n}\n")},
		"01-intro/02-add/solution/main.go":  {Data: []byte("package main\n\nfunc Add(a, b int) int { return a + b }\n\nfunc main() {}\n")},
		"01-intro/03-read/lesson.json":      {Data: []byte(`{"title":"Read","kind":"text"}`)},
		"01-intro/03-read/lesson.md":        {Data: []byte("Just text.\n")},
	})
	if err != nil {
		t.Fatal(err)
	}

	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	srv, err := server.New(c, store, runner.Runner{}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	h := harness{handler: srv.Handler(listen)}

	page := h.do(t, http.MethodGet, "/", "", nil)
	m := regexp.MustCompile(`name="course-token" content="([0-9a-f]+)"`).FindStringSubmatch(page.Body.String())

	if page.Code != http.StatusOK || m == nil {
		t.Fatalf("index: %d, token found %v", page.Code, m != nil)
	}

	h.token = m[1]

	return h
}

func (h harness) do(t *testing.T, method, path, body string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, "http://"+listen+path, strings.NewReader(body))
	for k, v := range header {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)

	return rec
}

func (h harness) api(t *testing.T, method, path, body string, out any) int {
	t.Helper()

	rec := h.do(t, method, path, body, map[string]string{tokenHeader: h.token, "Sec-Fetch-Site": "same-origin"})
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body.String())
		}
	}

	return rec.Code
}

func TestIndexSetsSecurityHeaders(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	rec := h.do(t, http.MethodGet, "/", "", nil)

	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Fatalf("CSP = %q", csp)
	}

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff")
	}
}

func TestRequestsToOtherHostsAreRefused(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://attacker.example:3999/", nil)
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMisdirectedRequest {
		t.Fatalf("status = %d, want 421 for a rebound host name", rec.Code)
	}
}

func TestAPINeedsTokenAndSameOrigin(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	cases := map[string]map[string]string{
		"no token":    nil,
		"wrong token": {tokenHeader: strings.Repeat("0", 64)},
		"cross site":  {tokenHeader: h.token, "Sec-Fetch-Site": "cross-site"},
	}

	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rec := h.do(t, http.MethodPost, "/api/lessons/intro/hello/run", "", header)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", rec.Code)
			}
		})
	}
}

func TestLessonHTMLDropsRawHTML(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	var lesson struct {
		HTML  string `json:"html"`
		Files []struct {
			Name     string `json:"name"`
			Editable bool   `json:"editable"`
		} `json:"files"`
		Next *struct{ ID string } `json:"next"`
	}

	if code := h.api(t, http.MethodGet, "/api/lessons/intro/hello", "", &lesson); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}

	if !strings.Contains(lesson.HTML, "<em>hello</em>") || strings.Contains(lesson.HTML, "<script>") {
		t.Fatalf("html = %q", lesson.HTML)
	}

	if len(lesson.Files) != 1 || !lesson.Files[0].Editable || lesson.Next == nil || lesson.Next.ID != "intro/add" {
		t.Fatalf("lesson = %+v", lesson)
	}
}

func TestExerciseFlow(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	var res struct {
		Passed bool `json:"passed"`
		Done   bool `json:"done"`
		Tests  []struct {
			Name   string `json:"name"`
			Passed bool   `json:"passed"`
		} `json:"tests"`
	}

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/add/check", "", &res); code != http.StatusOK || res.Passed || res.Done {
		t.Fatalf("starting code: %d %+v, want a failing check", code, res)
	}

	if code := h.api(t, http.MethodPut, "/api/lessons/intro/add/files/main_test.go", "package main", nil); code != http.StatusForbidden {
		t.Fatalf("writing the tests: %d, want 403", code)
	}

	var solution []struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}

	if code := h.api(t, http.MethodGet, "/api/lessons/intro/add/solution", "", &solution); code != http.StatusOK || len(solution) != 1 {
		t.Fatalf("solution: %d %+v", code, solution)
	}

	if code := h.api(t, http.MethodPut, "/api/lessons/intro/add/files/main.go", solution[0].Content, nil); code != http.StatusOK {
		t.Fatalf("save: %d", code)
	}

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/add/check", "", &res); code != http.StatusOK || !res.Passed || !res.Done {
		t.Fatalf("solution: %d %+v, want a passing check", code, res)
	}

	var course struct {
		Progress map[string]struct{ Done bool } `json:"progress"`
	}

	h.api(t, http.MethodGet, "/api/course", "", &course)

	if !course.Progress["intro/add"].Done {
		t.Fatalf("progress = %+v", course.Progress)
	}
}

func TestTextLessonsCompleteByReading(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/read/run", "", nil); code != http.StatusBadRequest {
		t.Fatalf("run a text lesson: %d, want 400", code)
	}

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/read/done", "", nil); code != http.StatusOK {
		t.Fatalf("done: %d", code)
	}

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/hello/done", "", nil); code != http.StatusBadRequest {
		t.Fatalf("done on an example: %d, want 400", code)
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	var out struct{ Content string }

	if code := h.api(t, http.MethodPost, "/api/format", "package main\nfunc main(){}", &out); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}

	if out.Content != "package main\n\nfunc main() {}\n" {
		t.Fatalf("formatted = %q", out.Content)
	}

	rec := h.do(t, http.MethodPost, "/api/format", "package main\nfunc main( {", map[string]string{tokenHeader: h.token})
	if rec.Code != http.StatusUnprocessableEntity {
		body, _ := io.ReadAll(rec.Body)
		t.Fatalf("broken code: %d %s", rec.Code, body)
	}
}
