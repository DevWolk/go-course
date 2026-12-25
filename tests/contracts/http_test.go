package contracts_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DevWolk/go-course/internal/ship/web"
)

const (
	listen      = "127.0.0.1:3999"
	tokenHeader = "X-Course-Token"
)

var tokenMeta = regexp.MustCompile(`name="course-token" content="([0-9a-f]+)"`)

type harness struct {
	handler http.Handler
	token   string
}

func newHarness(t *testing.T) harness {
	t.Helper()

	files := fstest.MapFS{
		"intro/hello/lesson.json":  {Data: []byte(`{"title":"Hello","kind":"example"}`)},
		"intro/hello/lesson.md":    {Data: []byte("Say *hello*.\n\n<script>alert(1)</script>\n")},
		"intro/hello/code/main.go": {Data: []byte("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hello\") }\n")},
		"intro/read/lesson.json":   {Data: []byte(`{"title":"Read","kind":"text"}`)},
		"intro/read/lesson.md":     {Data: []byte("Just text.\n")},
	}
	maps.Copy(files, addFiles())

	a := openCourse(t, `["hello","add","read"]`, files)

	srv, err := a.Web(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	h := harness{handler: srv.Handler(listen)}

	page := h.do(t, http.MethodGet, "/", "", nil)
	m := tokenMeta.FindStringSubmatch(page.Body.String())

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

	if len(lesson.Files) != 1 || !lesson.Files[0].Editable || lesson.Next == nil || lesson.Next.ID != exercise {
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

	if code := h.api(t, http.MethodPost, "/api/lessons/"+exercise+"/check", "", &res); code != http.StatusOK || res.Passed || res.Done {
		t.Fatalf("starting code: %d %+v, want a failing check", code, res)
	}

	if code := h.api(t, http.MethodPut, "/api/lessons/"+exercise+"/files/main_test.go", "package main", nil); code != http.StatusForbidden {
		t.Fatalf("writing the tests: %d, want 403", code)
	}

	var solution []struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}

	if code := h.api(t, http.MethodGet, "/api/lessons/"+exercise+"/solution", "", &solution); code != http.StatusOK || len(solution) != 1 {
		t.Fatalf("solution: %d %+v", code, solution)
	}

	if code := h.api(t, http.MethodPut, "/api/lessons/"+exercise+"/files/main.go", solution[0].Content, nil); code != http.StatusOK {
		t.Fatalf("save: %d", code)
	}

	if code := h.api(t, http.MethodPost, "/api/lessons/"+exercise+"/check", "", &res); code != http.StatusOK || !res.Passed || !res.Done {
		t.Fatalf("solution: %d %+v, want a passing check", code, res)
	}

	var course struct {
		Progress map[string]struct{ Done bool } `json:"progress"`
	}

	h.api(t, http.MethodGet, "/api/course", "", &course)

	if !course.Progress[exercise].Done {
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

func TestResetNeedsCode(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	if code := h.api(t, http.MethodPost, "/api/lessons/intro/read/reset", "", nil); code != http.StatusBadRequest {
		t.Fatalf("reset a text lesson: %d, want 400", code)
	}
}

func TestLessonsOpenAtTheSameTime(t *testing.T) {
	t.Parallel()

	h := newHarness(t)

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			for _, id := range []string{"hello", "add", "read"} {
				if code := h.api(t, http.MethodGet, "/api/lessons/intro/"+id, "", nil); code != http.StatusOK {
					t.Errorf("%s: %d", id, code)
				}
			}
		})
	}

	wg.Wait()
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

func TestStoppingTheServerStopsARunningLesson(t *testing.T) {
	t.Parallel()

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	addr := ln.Addr().String()
	srv := newLoopServer(t)
	ctx, stop := context.WithCancel(t.Context())
	served := make(chan error, 1)

	go func() { served <- srv.Serve(ctx, ln) }()

	defer stop()

	token := ""
	do := func(method, path string) (int, []byte) {
		req, err := http.NewRequestWithContext(t.Context(), method, "http://"+addr+path, nil)
		if err != nil {
			t.Error(err)
			return 0, nil
		}

		req.Header.Set(tokenHeader, token)

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Error(err)
			return 0, nil
		}
		defer res.Body.Close()

		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Error(err)
		}

		return res.StatusCode, body
	}

	_, page := do(http.MethodGet, "/")
	token = string(tokenMeta.FindSubmatch(page)[1])

	_, body := do(http.MethodGet, "/api/lessons/intro/loop")

	var lesson struct{ Dir string }
	if err := json.Unmarshal(body, &lesson); err != nil || lesson.Dir == "" {
		t.Fatalf("lesson: %v %s", err, body)
	}

	ran := make(chan int, 1)

	go func() {
		status, _ := do(http.MethodPost, "/api/lessons/intro/loop/run")
		ran <- status
	}()

	for start := time.Now(); ; time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(lesson.Dir, "started")); err == nil {
			break
		}

		if time.Since(start) > 30*time.Second {
			t.Fatal("the lesson's program did not start")
		}
	}

	stop()

	for name, result := range map[string]func() bool{
		"the run is reported": func() bool { return <-ran == http.StatusOK },
		"Serve returns nil":   func() bool { return <-served == nil },
	} {
		ok := make(chan bool, 1)
		go func() { ok <- result() }()

		select {
		case good := <-ok:
			if !good {
				t.Errorf("after stopping the server, want: %s", name)
			}
		case <-time.After(4 * time.Second): // before the server gives up on open requests
			t.Errorf("nothing after 4s, want: %s", name)
		}
	}
}

// newLoopServer serves a course with one lesson whose program never ends.
func newLoopServer(t *testing.T) *web.Server {
	t.Helper()

	a := openCourse(t, `["loop"]`, fstest.MapFS{
		"intro/loop/lesson.json":  {Data: []byte(`{"title":"Loop","kind":"example"}`)},
		"intro/loop/lesson.md":    {Data: []byte("Loop.\n")},
		"intro/loop/code/main.go": {Data: []byte("package main\n\nimport \"os\"\n\nfunc main() {\n\t_ = os.WriteFile(\"started\", nil, 0o600)\n\tfor {\n\t}\n}\n")},
	})

	srv, err := a.Web(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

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

	a := openCourse(t, `["table"]`, fstest.MapFS{
		"intro/table/lesson.json": {Data: []byte(`{"title":"Table","kind":"text"}`)},
		"intro/table/lesson.md":   {Data: []byte("| Name | Value |\n| ---- | ----: |\n| a | 1 |\n")},
	})

	srv, err := a.Web(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	h := harness{handler: srv.Handler(listen)}
	page := h.do(t, http.MethodGet, "/", "", nil)
	h.token = tokenMeta.FindStringSubmatch(page.Body.String())[1]

	var lesson struct{ HTML string }
	if code := h.api(t, http.MethodGet, "/api/lessons/intro/table", "", &lesson); code != http.StatusOK {
		t.Fatalf("lesson: %d", code)
	}

	if !strings.Contains(lesson.HTML, `<td align="right">1</td>`) || strings.Contains(lesson.HTML, "style=") {
		t.Fatalf("html = %s, want the alignment as an align attribute and no style attribute", lesson.HTML)
	}
}
