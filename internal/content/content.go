// Package content loads the course from a directory tree:
//
//	course.json                    title, then parts, chapters and lessons in order
//	chapter/lesson/lesson.json
//	chapter/lesson/lesson.md
//	chapter/lesson/code/...        files the learner sees and runs
//	chapter/lesson/solution/...    replacements for editable files
//
// course.json is the layout: the only place that orders the course and
// names its parts and chapters. A lesson ID is "chapter/lesson", the slugs of
// its two directories.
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
	slugName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	fileName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
)

// Layout is course.json: the course title and every part, chapter and
// lesson in order.
type Layout struct {
	Title string       `json:"title"`
	Parts []LayoutPart `json:"parts"`
}

// LayoutPart is a titled group of chapters. A practice part holds problems
// to solve rather than lessons; the UI counts its progress separately.
type LayoutPart struct {
	Title    string          `json:"title"`
	Practice bool            `json:"practice,omitempty"`
	Chapters []LayoutChapter `json:"chapters"`
}

// LayoutChapter is a chapter and its lessons in order.
type LayoutChapter struct {
	Slug    string         `json:"slug"`
	Title   string         `json:"title"`
	Summary string         `json:"summary,omitempty"`
	Lessons []LayoutLesson `json:"lessons"`
}

// LayoutLesson names a lesson directory. From lists the upstream material
// an imported lesson is built from, such as "tour:basics/packages"; it is
// empty for a hand-written lesson. Only the importer reads From.
type LayoutLesson struct {
	Slug string
	From []string
}

// UnmarshalJSON reads a hand-written lesson as its slug and an imported one
// as {"slug": ..., "from": [...]}.
func (l *LayoutLesson) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &l.Slug); err == nil {
		return nil
	}

	var v struct {
		Slug string   `json:"slug"`
		From []string `json:"from"`
	}

	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&v); err != nil {
		return err
	}

	if len(v.From) == 0 {
		return fmt.Errorf("lesson %q: an object entry needs \"from\"; write a hand-written lesson as its slug", v.Slug)
	}

	l.Slug, l.From = v.Slug, v.From

	return nil
}

// MarshalJSON writes the form UnmarshalJSON reads.
func (l LayoutLesson) MarshalJSON() ([]byte, error) {
	if len(l.From) == 0 {
		return json.Marshal(l.Slug)
	}

	return json.Marshal(struct {
		Slug string   `json:"slug"`
		From []string `json:"from"`
	}{l.Slug, l.From})
}

// ReadLayout reads and checks course.json without loading the lessons.
func ReadLayout(fsys fs.FS) (*Layout, error) {
	var lay Layout
	if err := readJSON(fsys, "course.json", &lay); err != nil {
		return nil, err
	}

	var errs []error

	if lay.Title == "" {
		errs = append(errs, errors.New("course.json: no title"))
	}

	chapters := map[string]bool{}

	for _, p := range lay.Parts {
		if p.Title == "" {
			errs = append(errs, errors.New("course.json: a part has no title"))
		}

		for _, ch := range p.Chapters {
			errs = append(errs, checkChapter(ch, chapters)...)
		}
	}

	if len(chapters) == 0 && len(errs) == 0 {
		errs = append(errs, errors.New("course.json: no chapters"))
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return &lay, nil
}

func checkChapter(ch LayoutChapter, seen map[string]bool) []error {
	var errs []error

	switch {
	case !slugName.MatchString(ch.Slug):
		errs = append(errs, fmt.Errorf("course.json: chapter slug %q must be lower-case words joined by hyphens", ch.Slug))
	case seen[ch.Slug]:
		errs = append(errs, fmt.Errorf("course.json: chapter slug %q is already used", ch.Slug))
	}

	seen[ch.Slug] = true

	if ch.Title == "" {
		errs = append(errs, fmt.Errorf("course.json: chapter %s has no title", ch.Slug))
	}

	if len(ch.Lessons) == 0 {
		errs = append(errs, fmt.Errorf("course.json: chapter %s has no lessons", ch.Slug))
	}

	lessons := map[string]bool{}

	for _, l := range ch.Lessons {
		switch {
		case !slugName.MatchString(l.Slug):
			errs = append(errs, fmt.Errorf("course.json: lesson slug %q in %s must be lower-case words joined by hyphens", l.Slug, ch.Slug))
		case lessons[l.Slug]:
			errs = append(errs, fmt.Errorf("course.json: lesson %s/%s is listed twice", ch.Slug, l.Slug))
		}

		lessons[l.Slug] = true
	}

	return errs
}

type lessonMeta struct {
	Title      string `json:"title"`
	Kind       Kind   `json:"kind"`
	Expect     Expect `json:"expect"`
	ExitCode   int    `json:"exitCode"`
	Race       bool   `json:"race"`
	Reason     string `json:"reason"`
	Sources    []Link `json:"sources"`
	RealCode   []Link `json:"realCode"`
	References []Link `json:"references"`
	// ReadOnly lists top-level .go files of code/ that the learner reads
	// but does not edit, such as the types an exercise's tests rely on.
	ReadOnly []string `json:"readOnly"`
}

// Load reads and validates the course in fsys.
func Load(fsys fs.FS) (*Course, error) {
	lay, err := ReadLayout(fsys)
	if err != nil {
		return nil, err
	}

	c := &Course{Title: lay.Title, byID: map[string]int{}}

	errs := unlistedDirs(fsys, lay)

	for _, p := range lay.Parts {
		for _, lc := range p.Chapters {
			ch := &Chapter{Slug: lc.Slug, Title: lc.Title, Summary: lc.Summary, Part: p.Title, Practice: p.Practice}

			for _, ll := range lc.Lessons {
				l, err := loadLesson(fsys, ch.Slug, path.Join(ch.Slug, ll.Slug))
				if err != nil {
					errs = append(errs, err)
					continue
				}

				ch.Lessons = append(ch.Lessons, l)
				c.byID[l.ID] = len(c.order)
				c.order = append(c.order, l)
			}

			c.Chapters = append(c.Chapters, ch)
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return c, nil
}

// unlistedDirs reports chapter and lesson directories that course.json does
// not list: they would never be shown.
func unlistedDirs(fsys fs.FS, lay *Layout) []error {
	listed := map[string]map[string]bool{}

	for _, p := range lay.Parts {
		for _, ch := range p.Chapters {
			listed[ch.Slug] = map[string]bool{}
			for _, l := range ch.Lessons {
				listed[ch.Slug][l.Slug] = true
			}
		}
	}

	var errs []error

	for chapter, lessons := range dirs(fsys, ".", &errs) {
		if listed[chapter] == nil {
			errs = append(errs, fmt.Errorf("directory %s is not a chapter in course.json", chapter))
			continue
		}

		for lesson := range lessons {
			if !listed[chapter][lesson] {
				errs = append(errs, fmt.Errorf("directory %s/%s is not a lesson in course.json", chapter, lesson))
			}
		}
	}

	return errs
}

// dirs returns the subdirectories of dir and, for each, its own
// subdirectories.
func dirs(fsys fs.FS, dir string, errs *[]error) map[string]map[string]bool {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		*errs = append(*errs, err)
		return nil
	}

	out := map[string]map[string]bool{}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		sub, err := fs.ReadDir(fsys, path.Join(dir, e.Name()))
		if err != nil {
			*errs = append(*errs, err)
			continue
		}

		out[e.Name()] = map[string]bool{}

		for _, s := range sub {
			if s.IsDir() {
				out[e.Name()][s.Name()] = true
			}
		}
	}

	return out
}

func loadLesson(fsys fs.FS, chapter, dir string) (*Lesson, error) {
	if _, err := fs.Stat(fsys, dir); err != nil {
		return nil, fmt.Errorf("lesson %s is in course.json but has no directory", dir)
	}

	var meta lessonMeta
	if err := readJSON(fsys, path.Join(dir, "lesson.json"), &meta); err != nil {
		return nil, err
	}

	body, err := fs.ReadFile(fsys, path.Join(dir, "lesson.md"))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}

	l := &Lesson{
		ID:         chapter + "/" + path.Base(dir),
		Chapter:    chapter,
		Title:      meta.Title,
		Kind:       meta.Kind,
		Expect:     meta.Expect,
		ExitCode:   meta.ExitCode,
		Race:       meta.Race,
		Reason:     meta.Reason,
		Sources:    meta.Sources,
		RealCode:   meta.RealCode,
		References: meta.References,
		Body:       string(body),
	}

	if l.Files, err = readTree(fsys, path.Join(dir, "code"), true); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}

	if err := markReadOnly(l.Files, meta.ReadOnly); err != nil {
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
			if k.Title == "" || !strings.HasPrefix(k.URL, "https://") && !isLessonLink(k, l.References) {
				errs = append(errs, fmt.Errorf("link %q needs a title and an https URL", k.URL))
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}

	return nil
}

// isLessonLink reports whether k is a further-reading link to another lesson
// of the course, "#/chapter/lesson".
func isLessonLink(k Link, references []Link) bool {
	return strings.HasPrefix(k.URL, "#/") && slices.Contains(references, k)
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

	return append(errs, validateExpect(l)...)
}

// validateExpect checks the expectation, exit status and reason of a lesson.
func validateExpect(l *Lesson) []error {
	var errs []error

	switch l.Expect {
	case ExpectRuns, ExpectBuildError:
	case ExpectTestsPass, ExpectTestsBuildError:
		if l.Kind != KindExercise {
			errs = append(errs, fmt.Errorf("only an exercise has tests, which expect %q is about", l.Expect))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown expect %q", l.Expect))
	}

	switch {
	case (l.Expect != ExpectRuns || l.ExitCode != 0) && l.Kind == KindText:
		errs = append(errs, errors.New("a text lesson has no code to expect anything of"))
	case l.ExitCode < 0 || l.ExitCode > 125:
		errs = append(errs, fmt.Errorf("exitCode %d is not a program's exit status", l.ExitCode))
	case l.ExitCode != 0 && l.Expect == ExpectBuildError:
		errs = append(errs, errors.New("code that does not build has no exit status"))
	}

	if l.Race && l.Kind != KindExercise {
		errs = append(errs, errors.New("only an exercise has tests to run with the race detector"))
	}

	if special := l.Expect != ExpectRuns || l.ExitCode != 0; special != (l.Reason != "") {
		errs = append(errs, errors.New("expect and a non-zero exitCode need a reason, and a reason needs one of them"))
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

// markReadOnly makes the named files, which must be editable, read-only
// and sorts them after the editable files.
func markReadOnly(files []File, names []string) error {
	for _, name := range names {
		i := slices.IndexFunc(files, func(f File) bool { return f.Name == name })
		if i < 0 || !files[i].Editable {
			return fmt.Errorf("readOnly: %s is not an editable file in code/", name)
		}

		files[i].Editable = false
	}

	sortFiles(files)

	return nil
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

	sortFiles(files)

	return files, err
}

// sortFiles puts the editable files first, each group by name.
func sortFiles(files []File) {
	slices.SortFunc(files, func(a, b File) int {
		if a.Editable != b.Editable {
			if a.Editable {
				return -1
			}

			return 1
		}

		return strings.Compare(a.Name, b.Name)
	})
}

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
