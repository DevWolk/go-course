package main

import (
	"path/filepath"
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
			tests: "package main\n\nimport \"testing\"\n\nvar (\n\tseen = map[string]bool{}\n\ttestCases, _ = 1, 2\n)\n\nconst maxNames = 3\n\ntype student struct{}\n\nfunc (s student) id() int { return 0 }\n\nfunc (r *Robot) String() string { return \"\" }\n\nfunc diff(a, b string) string { return a + b }\n\nfunc TestName(t *testing.T) {}\n",
			want: lesson + "\n## Names the tests use\n\nThe test files are part of the same package and already declare `Robot.String`, `diff`, `maxNames`, `seen`, `student`. " +
				"Give your own declarations other names, or the tests do not build.\n",
		},
		"names only a test would have": {
			tests: "package main\n\nimport \"testing\"\n\ntype testCase struct{}\n\nvar addCases = []testCase{}\n\nfunc BenchmarkName(b *testing.B) {}\n",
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
