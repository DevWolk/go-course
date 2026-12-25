package lessons

import (
	"time"

	"github.com/DevWolk/go-course/internal/containers/content"
	"github.com/DevWolk/go-course/internal/containers/progress"
	"github.com/DevWolk/go-course/internal/containers/workspace"
)

// Actions is what a learner can do with the course apart from its code.
type Actions struct {
	Outline  OutlineAction
	Open     OpenAction
	Solution SolutionAction
	MarkRead MarkReadAction
}

// New returns the actions on a course.
func New(c *content.Course, files *workspace.Store, done *progress.Store) Actions {
	return Actions{
		Outline:  OutlineAction{c, done},
		Open:     OpenAction{c, files, done},
		Solution: SolutionAction{c},
		MarkRead: MarkReadAction{c, done},
	}
}

// OutlineAction lists the course.
type OutlineAction struct {
	course   *content.Course
	progress *progress.Store
}

// Run returns every chapter and lesson with the learner's progress.
func (a OutlineAction) Run() (Outline, error) {
	p, err := a.progress.All()
	if err != nil {
		return Outline{}, err
	}

	return Outline{Title: a.course.Title, Chapters: a.course.Chapters, Progress: p, GoMod: workspace.GoMod()}, nil
}

// OpenAction opens a lesson.
type OpenAction struct {
	course   *content.Course
	files    *workspace.Store
	progress *progress.Store
}

// Run returns the lesson with the learner's files.
func (a OpenAction) Run(id string) (Page, error) {
	l, err := a.course.Lesson(id)
	if err != nil {
		return Page{}, err
	}

	page := Page{Lesson: l, HasSolution: len(l.Solution) > 0}

	if l.HasCode() {
		if page.Files, err = a.files.Files(l); err != nil {
			return Page{}, err
		}

		page.Dir = a.files.Dir(l)
	}

	p, err := a.progress.All()
	if err != nil {
		return Page{}, err
	}

	page.Done = p[id].Done
	prev, next := a.course.Neighbours(id)
	page.Prev, page.Next = ref(prev), ref(next)

	return page, nil
}

func ref(l *content.Lesson) *Ref {
	if l == nil {
		return nil
	}

	return &Ref{ID: l.ID, Title: l.Title}
}

// SolutionAction shows a solution.
type SolutionAction struct{ course *content.Course }

// Run returns the files of the lesson's solution.
func (a SolutionAction) Run(id string) ([]content.File, error) {
	l, err := a.course.Lesson(id)
	if err != nil {
		return nil, err
	}

	if len(l.Solution) == 0 {
		return nil, ErrNoSolution
	}

	return l.Solution, nil
}

// MarkReadAction completes a text lesson. A lesson with code completes when
// it is run or checked.
type MarkReadAction struct {
	course   *content.Course
	progress *progress.Store
}

// Run records the lesson as done.
func (a MarkReadAction) Run(id string) error {
	l, err := a.course.Lesson(id)
	if err != nil {
		return err
	}

	if l.Kind != content.KindText {
		return ErrNotText
	}

	return a.progress.Complete(id, time.Now())
}
