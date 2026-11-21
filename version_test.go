package course_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	course "github.com/DevWolk/go-course"
)

// TestGoVersionIsWrittenOnce checks the files that cannot read .go-version
// against it.
func TestGoVersionIsWrittenOnce(t *testing.T) {
	t.Parallel()

	version, language := course.GoVersion(), course.GoLanguage()
	if !regexp.MustCompile(`^1\.[0-9]+\.[0-9]+$`).MatchString(version) || language+"."+version[strings.LastIndexByte(version, '.')+1:] != version {
		t.Fatalf(".go-version = %q, language %q; want a release such as 1.27.4", version, language)
	}

	for name, want := range map[string]string{
		"go.mod":            "\ngo " + language + ".0\n",
		"tools.mod":         "\ngo " + version + "\n",
		"README.md":         "needs Go " + language + " or newer",
		"docker/Dockerfile": "FROM golang:${GO_VERSION}-",
		// The overlay's go.mod matches the lessons' workspace module.
		"tools/importcourse/overlay/go.mod": "\ngo " + language + "\n",
		// The lesson on modules quotes the lessons' own go.mod.
		"_content/packages/modules/lesson.md": "module lesson\n\ngo " + language + "\n```",
	} {
		data, err := os.ReadFile(name) //nolint:gosec // G304: the names are the constants above
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), want) {
			t.Errorf("%s does not contain %q; run make go-update VERSION=%s", name, want, version)
		}
	}
}
