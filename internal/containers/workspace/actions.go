package workspace

import (
	"go/format"

	"github.com/DevWolk/go-course/internal/containers/content"
)

// Actions is what a learner can do with the files of a lesson.
type Actions struct {
	Path   PathAction
	Save   SaveAction
	Reset  ResetAction
	Format FormatAction
}

// New returns the actions on the files in store.
func New(c *content.Course, store *Store) Actions {
	return Actions{Path: PathAction{c, store}, Save: SaveAction{c, store}, Reset: ResetAction{c, store}}
}

// PathAction finds the directory to open in an editor.
type PathAction struct {
	course *content.Course
	store  *Store
}

// Run puts the lesson's files into its directory and returns it.
func (a PathAction) Run(id string) (string, error) {
	l, err := a.course.LessonWithCode(id)
	if err != nil {
		return "", err
	}

	return a.store.Prepare(l)
}

// SaveAction saves what the learner typed.
type SaveAction struct {
	course *content.Course
	store  *Store
}

// Run replaces a file of the lesson and returns its new version. base is the
// version the learner edited; if the file has changed since, Run leaves it
// and returns a *ConflictError. An empty base replaces any version.
func (a SaveAction) Run(id, name string, data []byte, base string) (string, error) {
	l, err := a.course.Lesson(id)
	if err != nil {
		return "", err
	}

	return a.store.Save(l, name, data, base)
}

// ResetAction gives the learner the starting code again.
type ResetAction struct {
	course *content.Course
	store  *Store
}

// Run replaces the editable files and returns all files of the lesson.
func (a ResetAction) Run(id string) ([]File, error) {
	l, err := a.course.LessonWithCode(id)
	if err != nil {
		return nil, err
	}

	if err := a.store.Reset(l); err != nil {
		return nil, err
	}

	return a.store.Files(l)
}

// FormatAction formats code like gofmt.
type FormatAction struct{}

// Run returns src formatted, or the syntax error that prevents it.
func (FormatAction) Run(src []byte) ([]byte, error) { return format.Source(src) }
