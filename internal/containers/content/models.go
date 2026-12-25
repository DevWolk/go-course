package content

import (
	"slices"

	"github.com/DevWolk/go-course/internal/ship/fault"
)

// Errors for a lesson that is asked for by its ID.
var (
	ErrNoLesson = fault.New(fault.NotFound, "no such lesson")
	ErrNoCode   = fault.New(fault.Invalid, "this lesson has no code")
)

// Kind tells the UI which actions a lesson offers.
type Kind string

// Lesson kinds.
const (
	KindText     Kind = "text"     // prose only
	KindExample  Kind = "example"  // runnable code
	KindExercise Kind = "exercise" // code checked by tests
)

// Expect describes starting code that does not behave as usual: it does
// not build, or an exercise's tests already pass.
type Expect string

// Expectations for a lesson's code as the learner first gets it.
const (
	// ExpectRuns is the usual case: the code builds and runs to its exit
	// status, and an exercise's tests fail.
	ExpectRuns Expect = ""
	// ExpectBuildError marks an example that shows a compile error on
	// purpose, or an exercise whose starting code does not build until the
	// learner writes the missing part.
	ExpectBuildError Expect = "build-error"
	// ExpectTestsPass marks a refactoring exercise: the starting code works
	// and passes the tests, and the learner rewrites it so that they still
	// pass.
	ExpectTestsPass Expect = "tests-pass"
	// ExpectTestsBuildError marks an exercise whose program runs but whose
	// tests do not build until the learner declares the names they use,
	// which the lesson asks for first.
	ExpectTestsBuildError Expect = "tests-build-error"
)

// Link is a titled URL: a source the lesson adapts, a place in real code or
// further reading.
type Link struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	License string `json:"license,omitempty"`
	Note    string `json:"note,omitempty"`
}

// File is one file of a lesson's code or solution, relative to that directory.
type File struct {
	Name string `json:"name"`
	Data []byte `json:"-"`
	// Editable files are the learner's to change: top-level .go files that are
	// not tests and that lesson.json does not list as read-only. Tests and
	// helper packages are read-only.
	Editable bool `json:"editable"`
}

// Lesson is one page of the course.
type Lesson struct {
	ID      string `json:"id"`
	Chapter string `json:"chapter"`
	Title   string `json:"title"`
	Kind    Kind   `json:"kind"`
	Expect  Expect `json:"expect,omitempty"`
	// ExitCode is the status the program ends with as the learner first gets
	// it: an example that panics on purpose, or an exercise whose starting
	// code fails in the way the exercise fixes. A solution always exits 0.
	ExitCode int `json:"exitCode,omitempty"`
	// Race makes Check run the tests with the race detector: the learner
	// writes code that several goroutines run.
	Race bool `json:"race,omitempty"`
	// Reason says why Expect or ExitCode is set.
	Reason     string `json:"reason,omitempty"`
	Sources    []Link `json:"sources,omitempty"`
	RealCode   []Link `json:"realCode,omitempty"`
	References []Link `json:"references,omitempty"`
	Body       string `json:"-"`
	Files      []File `json:"-"`
	Solution   []File `json:"-"`
}

// HasCode reports whether the lesson has files to edit and run.
func (l *Lesson) HasCode() bool { return len(l.Files) > 0 }

// Chapter groups lessons under a title.
type Chapter struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Summary string `json:"summary,omitempty"`
	Part    string `json:"part,omitempty"`
	// Practice is set for chapters of a practice part.
	Practice bool      `json:"practice,omitempty"`
	Lessons  []*Lesson `json:"lessons"`
}

// Course is the loaded content.
type Course struct {
	Title    string     `json:"title"`
	Chapters []*Chapter `json:"chapters"`
	order    []*Lesson
	byID     map[string]int
}

// NewCourse returns a course with the chapters in order.
func NewCourse(title string, chapters ...*Chapter) *Course {
	c := &Course{Title: title, Chapters: chapters, byID: map[string]int{}}

	for _, ch := range chapters {
		for _, l := range ch.Lessons {
			c.byID[l.ID] = len(c.order)
			c.order = append(c.order, l)
		}
	}

	return c
}

// Lesson returns the lesson with the given ID, or ErrNoLesson.
func (c *Course) Lesson(id string) (*Lesson, error) {
	i, ok := c.byID[id]
	if !ok {
		return nil, ErrNoLesson
	}

	return c.order[i], nil
}

// LessonWithCode returns the lesson with the given ID, or ErrNoCode when it
// has no files to edit and run.
func (c *Course) LessonWithCode(id string) (*Lesson, error) {
	l, err := c.Lesson(id)
	if err == nil && !l.HasCode() {
		return nil, ErrNoCode
	}

	return l, err
}

// Lessons returns all lessons in course order.
func (c *Course) Lessons() []*Lesson { return slices.Clone(c.order) }

// Neighbours returns the lessons before and after id, or nil at either end.
func (c *Course) Neighbours(id string) (prev, next *Lesson) {
	i, ok := c.byID[id]
	if !ok {
		return nil, nil
	}

	if i > 0 {
		prev = c.order[i-1]
	}

	if i+1 < len(c.order) {
		next = c.order[i+1]
	}

	return prev, next
}
