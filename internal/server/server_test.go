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
	"time"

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
		"course.json": {Data: []byte(`{"title":"Test course","parts":[{"title":"Part","chapters":[` +
			`{"slug":"intro","title":"Intro","lessons":["hello","add","read"]}]}]}`)},
		"intro/hello/lesson.json":     {Data: []byte(`{"title":"Hello","kind":"example"}`)},
		"intro/hello/lesson.md":       {Data: []byte("Say *hello*.\n\n<script>alert(1)</script>\n")},
		"intro/hello/code/main.go":    {Data: []byte("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hello\") }\n")},
		"intro/add/lesson.json":       {Data: []byte(`{"title":"Add","kind":"exercise"}`)},
		"intro/add/lesson.md":         {Data: []byte("Write Add.\n")},
		"intro/add/code/main.go":      {Data: []byte("package main\n\nfunc Add(a, b int) int { return 0 }\n\nfunc main() {}\n")},
		"intro/add/code/main_test.go": {Data: []byte("package main\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"Add(2, 3) != 5\")\n\t}\n}\n")},
		"intro/add/solution/main.go":  {Data: []byte("package main\n\nfunc Add(a, b int) int { return a + b }\n\nfunc main() {}\n")},
		"intro/read/lesson.json":      {Data: []byte(`{"title":"Read","kind":"text"}`)},
		"intro/read/lesson.md":        {Data: []byte("Just text.\n")},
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

func TestOtherLoopbackNamesOfTheListenerAreAllowed(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ listen, host string }{
		{"127.0.0.2:3999", "127.0.0.2:3999"},
		{"[::1]:3999", "[::1]:3999"},
		{"127.0.0.1:80", "localhost"},
	} {
		srv := newLoopServer(t)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+tc.host+"/", nil)
		rec := httptest.NewRecorder()
		srv.Handler(tc.listen).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("listening on %s, Host %s: status %d, want 200", tc.listen, tc.host, rec.Code)
		}
	}
}

func TestCloseStopsARunningLesson(t *testing.T) {
	t.Parallel()

	srv := newLoopServer(t)
	h := harness{handler: srv.Handler(listen)}

	page := h.do(t, http.MethodGet, "/", "", nil)
	h.token = regexp.MustCompile(`name="course-token" content="([0-9a-f]+)"`).FindStringSubmatch(page.Body.String())[1]

	done := make(chan int)

	go func() {
		done <- h.api(t, http.MethodPost, "/api/lessons/intro/loop/run", "", nil)
	}()

	time.Sleep(3 * time.Second) // let the build finish and the loop start

	start := time.Now()

	srv.Close()

	select {
	case code := <-done:
		if code != http.StatusOK {
			t.Fatalf("run status = %d, want the stopped run reported", code)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("the run did not end after Close")
	}

	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Fatalf("Close took %s", elapsed)
	}

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/loop/run", "", nil); code != http.StatusServiceUnavailable {
		t.Fatalf("run after Close: status %d, want 503", code)
	}
}

// newLoopServer serves a course with one lesson whose program never ends.
func newLoopServer(t *testing.T) *server.Server {
	t.Helper()

	c, err := content.Load(fstest.MapFS{
		"course.json": {Data: []byte(`{"title":"Test course","parts":[{"title":"Part","chapters":[` +
			`{"slug":"intro","title":"Intro","lessons":["loop"]}]}]}`)},
		"intro/loop/lesson.json":  {Data: []byte(`{"title":"Loop","kind":"example"}`)},
		"intro/loop/lesson.md":    {Data: []byte("Loop.\n")},
		"intro/loop/code/main.go": {Data: []byte("package main\n\nfunc main() { for {} }\n")},
	})
	if err != nil {
		t.Fatal(err)
	}

	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	srv, err := server.New(c, store, runner.Runner{Timeout: time.Minute}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(srv.Close)

	return srv
}

func TestSaveRefusesToOverwriteAChangeMadeElsewhere(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	var lesson struct {
		Files []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"files"`
	}

	if code := h.api(t, http.MethodGet, "/api/lessons/intro/hello", "", &lesson); code != http.StatusOK || len(lesson.Files) == 0 || lesson.Files[0].Version == "" {
		t.Fatalf("lesson: %d %+v, want files with versions", code, lesson)
	}

	put := func(body, version string) *httptest.ResponseRecorder {
		return h.do(t, http.MethodPut, "/api/lessons/intro/hello/files/main.go", body, map[string]string{
			tokenHeader: h.token, "Sec-Fetch-Site": "same-origin", "If-Match": `"` + version + `"`,
		})
	}

	// A save from the version the page read goes through and names the new one.
	rec := put("package main\n\nfunc main() {}\n", lesson.Files[0].Version)

	var saved struct{ Version string }
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); rec.Code != http.StatusOK || err != nil || saved.Version == "" {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}

	// A second tab, or the editor, still holding the old version, is refused
	// and gets the file as it is now.
	rec = put("package main // stale\n", lesson.Files[0].Version)

	var conflict struct{ Content, Version string }
	if err := json.Unmarshal(rec.Body.Bytes(), &conflict); rec.Code != http.StatusPreconditionFailed || err != nil ||
		conflict.Content != "package main\n\nfunc main() {}\n" || conflict.Version != saved.Version {
		t.Fatalf("stale save: %d %s, want 412 with the current file", rec.Code, rec.Body.String())
	}
}

func TestTableAlignmentSurvivesTheContentSecurityPolicy(t *testing.T) {
	t.Parallel()

	c, err := content.Load(fstest.MapFS{
		"course.json": {Data: []byte(`{"title":"Test course","parts":[{"title":"Part","chapters":[` +
			`{"slug":"intro","title":"Intro","lessons":["table"]}]}]}`)},
		"intro/table/lesson.json": {Data: []byte(`{"title":"Table","kind":"text"}`)},
		"intro/table/lesson.md":   {Data: []byte("| Name | Value |\n| ---- | ----: |\n| a | 1 |\n")},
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
	h.token = regexp.MustCompile(`name="course-token" content="([0-9a-f]+)"`).FindStringSubmatch(page.Body.String())[1]

	var lesson struct{ HTML string }
	if code := h.api(t, http.MethodGet, "/api/lessons/intro/table", "", &lesson); code != http.StatusOK {
		t.Fatalf("lesson: %d", code)
	}

	if !strings.Contains(lesson.HTML, `<td align="right">1</td>`) || strings.Contains(lesson.HTML, "style=") {
		t.Fatalf("html = %s, want the alignment as an align attribute and no style attribute", lesson.HTML)
	}
}
