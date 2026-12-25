package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNoteTestNames(t *testing.T) {
	t.Parallel()

	const lesson = "Give every robot a name.\n"

	for name, tc := range map[string]struct {
		tests string
		want  string
	}{
		"names a learner could pick": {
			tests: "package main\n\nimport \"testing\"\n\nvar (\n\tseen = map[string]bool{}\n\ttestCases, _ = 1, 2\n)\n\nconst maxNames = 3\n\ntype student struct{}\n\nfunc (s student) id() int { return 0 }\n\nfunc (r *Robot) String() string { return \"\" }\n\nfunc generateString(a, b string) string { return a + b }\n\nfunc TestName(t *testing.T) {}\n",
			want: lesson + "\n## Names the tests use\n\nThe test files are part of the same package and already declare `Robot.String`, `generateString`, `maxNames`, `seen`, `student`. " +
				"Give your own declarations other names, or the tests do not build.\n",
		},
		"names only a test would have": {
			tests: "package main\n\nimport \"testing\"\n\ntype testCase struct{}\n\nvar addCases, colorsBench = []testCase{}, 0\n\nfunc runBenchmark() {}\n\ntype RobotTest struct{}\n\nfunc (RobotTest) Run() {}\n\nfunc BenchmarkName(b *testing.B) {}\n",
			want:  lesson,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			write(t, filepath.Join(dir, "lesson.md"), lesson)
			write(t, filepath.Join(dir, "code", "robot_test.go"), tc.tests)

			if err := noteTestNames(dir); err != nil {
				t.Fatal(err)
			}

			if got := read(t, filepath.Join(dir, "lesson.md")); got != tc.want {
				t.Fatalf("lesson.md =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestFinishNotesTheTestNamesOfPracticeProblemsOnly(t *testing.T) {
	t.Parallel()

	for _, practice := range []bool{false, true} {
		root := t.TempDir()
		l := imported{id: "easy/robot", dir: filepath.Join(root, "easy", "robot"), practice: practice}

		write(t, filepath.Join(l.dir, "lesson.md"), "Text.\n")
		write(t, filepath.Join(l.dir, "lesson.json"), `{"title":"Robot","kind":"exercise"}`)
		write(t, filepath.Join(l.dir, "code", "robot_test.go"), "package main\n\nvar seen int\n")

		if err := finish(config{overlay: filepath.Join(root, "overlay")}, l); err != nil {
			t.Fatal(err)
		}

		if noted := strings.Contains(read(t, filepath.Join(l.dir, "lesson.md")), "`seen`"); noted != practice {
			t.Errorf("practice %v: the lesson names seen: %v", practice, noted)
		}
	}
}
