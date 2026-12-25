// Package content is the authored course: its chapters and lessons, loaded and
// checked from a directory tree. The other containers and all adapters may use
// its types; they are the words the course is described in.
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

var fileName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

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

	var chapters []*Chapter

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
			}

			chapters = append(chapters, ch)
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return NewCourse(lay.Title, chapters...), nil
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
