package course_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	course "github.com/DevWolk/go-course"
	"github.com/DevWolk/go-course/internal/containers/content"
)

// TestReadmeCountsTheLessons keeps the lesson count in README.md current.
func TestReadmeCountsTheLessons(t *testing.T) {
	t.Parallel()

	c, err := content.Load(course.Content())
	if err != nil {
		t.Fatal(err)
	}

	practice := 0

	for _, ch := range c.Chapters {
		if ch.Practice {
			practice += len(ch.Lessons)
		}
	}

	total := len(c.Lessons())
	want := fmt.Sprintf("%d lessons: %d in the course and %d practice problems", total, total-practice, practice)

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(strings.Join(strings.Fields(string(readme)), " "), want) {
		t.Errorf("README.md does not say %q", want)
	}
}
