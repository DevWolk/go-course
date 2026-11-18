// Package content loads the course from a directory tree:
//
//	course.json
//	NN-chapter/chapter.json
//	NN-chapter/NN-lesson/lesson.json
//	NN-chapter/NN-lesson/lesson.md
//	NN-chapter/NN-lesson/code/...      files the learner sees and runs
//	NN-chapter/NN-lesson/solution/...  replacements for editable files
//
// The numeric prefixes order chapters and lessons and are not part of the
// lesson ID, which is "chapter/lesson".
package content

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Kind tells the UI which actions a lesson offers.
type Kind string

// Lesson kinds.
const (
	KindText     Kind = "text"     // prose only
	KindExample  Kind = "example"  // runnable code
	KindExercise Kind = "exercise" // code checked by tests
)

// Expect describes an example that is not meant to run cleanly.
type Expect string

// Expectations for examples.
const (
	ExpectRuns       Expect = ""            // builds, runs and exits 0
	ExpectBuildError Expect = "build-error" // shows a compile error on purpose
	ExpectNoRun      Expect = "no-run"      // panics or never ends on purpose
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
	// not tests. Tests and helper packages are read-only.
	Editable bool `json:"editable"`
}

// Lesson is one page of the course.
type Lesson struct {
	ID         string `json:"id"`
	Chapter    string `json:"chapter"`
	Title      string `json:"title"`
	Kind       Kind   `json:"kind"`
	Expect     Expect `json:"expect,omitempty"`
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
	Slug    string    `json:"slug"`
	Title   string    `json:"title"`
	Summary string    `json:"summary,omitempty"`
	Part    string    `json:"part,omitempty"`
	Lessons []*Lesson `json:"lessons"`
}

// Course is the loaded content.
type Course struct {
	Title    string     `json:"title"`
	Chapters []*Chapter `json:"chapters"`
	order    []*Lesson
	byID     map[string]int
}

// Lesson returns the lesson with the given ID.
func (c *Course) Lesson(id string) (*Lesson, bool) {
	i, ok := c.byID[id]
	if !ok {
		return nil, false
	}

	return c.order[i], true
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

var (
	orderedName = regexp.MustCompile(`^[0-9]{2,3}-([a-z0-9]+(?:-[a-z0-9]+)*)$`)
	fileName    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
)

type courseMeta struct {
	Title string `json:"title"`
}

type chapterMeta struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Part    string `json:"part"`
}

type lessonMeta struct {
	Title      string `json:"title"`
	Kind       Kind   `json:"kind"`
	Expect     Expect `json:"expect"`
	Sources    []Link `json:"sources"`
	RealCode   []Link `json:"realCode"`
	References []Link `json:"references"`
}

// Load reads and validates the course in fsys.
func Load(fsys fs.FS) (*Course, error) {
	var meta courseMeta
	if err := readJSON(fsys, "course.json", &meta); err != nil {
		return nil, err
	}

	c := &Course{Title: meta.Title, byID: map[string]int{}}

	chapters, err := orderedDirs(fsys, ".")
	if err != nil {
		return nil, err
	}

	var errs []error

	slugs := map[string]string{}

	for _, dir := range chapters {
		ch, err := loadChapter(fsys, dir)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		// Lesson IDs start with the chapter slug, so two chapters with one
		// slug could give two lessons one ID.
		if other, ok := slugs[ch.Slug]; ok {
			errs = append(errs, fmt.Errorf("%s: chapter slug %q is already used by %s", dir, ch.Slug, other))
			continue
		}

		slugs[ch.Slug] = dir

		for _, l := range ch.Lessons {
			c.byID[l.ID] = len(c.order)
			c.order = append(c.order, l)
		}

		c.Chapters = append(c.Chapters, ch)
	}

	if len(c.order) == 0 && len(errs) == 0 {
		errs = append(errs, errors.New("course has no lessons"))
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return c, nil
}

func loadChapter(fsys fs.FS, dir string) (*Chapter, error) {
	var meta chapterMeta
	if err := readJSON(fsys, path.Join(dir, "chapter.json"), &meta); err != nil {
		return nil, err
	}

	if meta.Title == "" {
		return nil, fmt.Errorf("%s: chapter.json has no title", dir)
	}

	ch := &Chapter{Slug: slug(dir), Title: meta.Title, Summary: meta.Summary, Part: meta.Part}

	lessons, err := orderedDirs(fsys, dir)
	if err != nil {
		return nil, err
	}

	var errs []error

	seen := map[string]bool{}

	for _, ld := range lessons {
		l, err := loadLesson(fsys, ch.Slug, path.Join(dir, ld))
		if err != nil {
			errs = append(errs, err)
			continue
		}

		if seen[l.ID] {
			errs = append(errs, fmt.Errorf("%s: duplicate lesson ID %s", dir, l.ID))
			continue
		}

		seen[l.ID] = true
		ch.Lessons = append(ch.Lessons, l)
	}

	if len(ch.Lessons) == 0 && len(errs) == 0 {
		errs = append(errs, fmt.Errorf("%s: chapter has no lessons", dir))
	}

	return ch, errors.Join(errs...)
}

func loadLesson(fsys fs.FS, chapter, dir string) (*Lesson, error) {
	var meta lessonMeta
	if err := readJSON(fsys, path.Join(dir, "lesson.json"), &meta); err != nil {
		return nil, err
	}

	body, err := fs.ReadFile(fsys, path.Join(dir, "lesson.md"))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}

	l := &Lesson{
		ID:         chapter + "/" + slug(path.Base(dir)),
		Chapter:    chapter,
		Title:      meta.Title,
		Kind:       meta.Kind,
		Expect:     meta.Expect,
		Sources:    meta.Sources,
		RealCode:   meta.RealCode,
		References: meta.References,
		Body:       string(body),
	}

	if l.Files, err = readTree(fsys, path.Join(dir, "code"), true); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}

	if l.Solution, err = readTree(fsys, path.Join(dir, "solution"), false); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}

	return l, validate(dir, l)
}

func validate(dir string, l *Lesson) error {
	var errs []error

	if l.Title == "" {
		errs = append(errs, errors.New("no title"))
	}

	errs = append(errs, validateKind(l)...)
	errs = append(errs, validateFiles(l)...)

	for _, links := range [][]Link{l.Sources, l.RealCode, l.References} {
		for _, k := range links {
			if k.Title == "" || !strings.HasPrefix(k.URL, "https://") {
				errs = append(errs, fmt.Errorf("link %q needs a title and an https URL", k.URL))
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}

	return nil
}

func validateKind(l *Lesson) []error {
	var errs []error

	switch l.Kind {
	case KindText:
		if l.HasCode() {
			errs = append(errs, errors.New("text lesson has code"))
		}
	case KindExample, KindExercise:
		if !slices.ContainsFunc(l.Files, func(f File) bool { return f.Editable }) {
			errs = append(errs, errors.New("no editable .go file in code/"))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown kind %q", l.Kind))
	}

	switch l.Expect {
	case ExpectRuns:
	case ExpectBuildError, ExpectNoRun:
		if l.Kind != KindExample {
			errs = append(errs, fmt.Errorf("expect %q is only for examples", l.Expect))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown expect %q", l.Expect))
	}

	return errs
}

func validateFiles(l *Lesson) []error {
	var errs []error

	hasTests := slices.ContainsFunc(l.Files, func(f File) bool { return strings.HasSuffix(f.Name, "_test.go") })
	if l.Kind == KindExercise && !hasTests {
		errs = append(errs, errors.New("exercise has no tests in code/"))
	}

	if l.Kind == KindExercise && len(l.Solution) == 0 {
		errs = append(errs, errors.New("exercise has no solution/"))
	}

	for _, s := range l.Solution {
		i := slices.IndexFunc(l.Files, func(f File) bool { return f.Name == s.Name })
		if i < 0 || !l.Files[i].Editable {
			errs = append(errs, fmt.Errorf("solution/%s does not replace an editable file", s.Name))
		}
	}

	return errs
}

// readTree reads every file below dir. A missing dir is an empty tree.
func readTree(fsys fs.FS, dir string, markEditable bool) ([]File, error) {
	var files []File

	err := fs.WalkDir(fsys, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		rel := strings.TrimPrefix(name, dir+"/")
		for part := range strings.SplitSeq(rel, "/") {
			if !fileName.MatchString(part) {
				return fmt.Errorf("unsupported file name %q", rel)
			}
		}

		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}

		editable := markEditable && !strings.Contains(rel, "/") &&
			strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, "_test.go")
		files = append(files, File{Name: rel, Data: data, Editable: editable})

		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	slices.SortFunc(files, func(a, b File) int {
		if a.Editable != b.Editable {
			if a.Editable {
				return -1
			}

			return 1
		}

		return strings.Compare(a.Name, b.Name)
	})

	return files, err
}

func orderedDirs(fsys fs.FS, dir string) ([]string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	var dirs []string

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		if !orderedName.MatchString(e.Name()) {
			return nil, fmt.Errorf("%s: directory %q must be named NN-slug", dir, e.Name())
		}

		dirs = append(dirs, e.Name())
	}

	slices.Sort(dirs)

	return dirs, nil
}

func slug(dir string) string { return orderedName.FindStringSubmatch(dir)[1] }

func readJSON(fsys fs.FS, name string, v any) error {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}

	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	return nil
}
