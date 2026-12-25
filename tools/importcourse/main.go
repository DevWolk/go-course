// Command importcourse builds the course's imported lessons from upstream
// material pinned in sources.json, at the places course.json gives them,
// then copies the course's own additions from the overlay over them.
//
//	go run ./tools/importcourse -fetch
//
// A lesson is imported when its course.json entry has "from"; the importer
// rewrites only those lesson directories and leaves hand-written lessons
// alone.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/DevWolk/go-course/internal/containers/content"
)

type config struct {
	out      string            // course content directory with course.json
	src      string            // upstream checkouts, one directory per source
	overlay  string            // course additions: <chapter>/<lesson>/<file>
	tourRefs string            // links added to Tour lessons, by lesson ID
	commits  map[string]string // pinned commit by source name, for source links
}

func main() {
	var cfg config

	flag.StringVar(&cfg.out, "out", "_content", "course content directory with course.json")
	flag.StringVar(&cfg.src, "src", ".cache/src", "directory holding the upstream checkouts")
	flag.StringVar(&cfg.overlay, "overlay", "tools/importcourse/overlay", "course additions copied over imported lessons")
	flag.StringVar(&cfg.tourRefs, "tour-references", "tools/importcourse/tour-references.json", "links added to Tour lessons, by lesson ID")

	sources := flag.String("sources", "tools/importcourse/sources.json", "upstream repositories and their pinned commits")
	doFetch := flag.Bool("fetch", false, "check out every source at its pinned commit first")

	flag.Parse()

	if err := importCourse(context.Background(), cfg, *sources, *doFetch); err != nil {
		fmt.Fprintln(os.Stderr, "importcourse:", err)
		os.Exit(1)
	}
}

func importCourse(ctx context.Context, cfg config, sourcesFile string, doFetch bool) error {
	sources, err := readSources(sourcesFile)
	if err != nil {
		return err
	}

	if doFetch {
		if err := fetchAll(ctx, cfg.src, sources); err != nil {
			return err
		}
	}

	cfg.commits = map[string]string{}
	for name, s := range sources {
		cfg.commits[name] = s.Commit
	}

	return run(cfg)
}

// imported is a lesson that course.json builds from upstream material.
type imported struct {
	id   string // chapter/lesson
	dir  string // its directory under the content directory
	from []string
	// practice is set for a problem of a practice part, whose text leaves the
	// learner to structure the code.
	practice bool
}

func run(cfg config) error {
	lay, err := content.ReadLayout(os.DirFS(cfg.out))
	if err != nil {
		return err
	}

	lessons, tour, other, gbe, err := imports(cfg, lay)
	if err != nil {
		return err
	}

	slides, err := importTour(cfg, tour)
	if err != nil {
		return err
	}

	books, err := lgwtLessons(cfg.out, lay)
	if err != nil {
		return err
	}

	if err := importOther(cfg, other, upstream{lgwtLessons: books, gbeLessons: gbe}); err != nil {
		return err
	}

	if err := copyOverlay(cfg.overlay, cfg.out, lessons); err != nil {
		return err
	}

	for _, l := range lessons {
		if err := finish(cfg, l); err != nil {
			return fmt.Errorf("%s: %w", l.id, err)
		}
	}

	return linkTourSlides(lessons, slides)
}

// imports lists the lessons of the layout that are imported, split by the
// importer that builds them, and maps each Go by Example slug to the lesson
// that imports it.
func imports(cfg config, lay *content.Layout) (lessons, tour, other []imported, gbe map[string]string, err error) {
	gbe = map[string]string{}

	for _, p := range lay.Parts {
		for _, ch := range p.Chapters {
			for _, l := range ch.Lessons {
				if len(l.From) == 0 {
					continue
				}

				im := imported{id: ch.Slug + "/" + l.Slug, dir: filepath.Join(cfg.out, ch.Slug, l.Slug), from: l.From, practice: p.Practice}
				lessons = append(lessons, im)

				for _, f := range l.From {
					if slug, ok := strings.CutPrefix(f, "gobyexample:"); ok {
						gbe[slug] = im.id
					}
				}

				switch kind, _, _ := strings.Cut(l.From[0], ":"); kind {
				case "tour":
					tour = append(tour, im)
				case "gobyexample", "exercism", "lgwt":
					other = append(other, im)
				default:
					return nil, nil, nil, nil, fmt.Errorf("%s: unknown source %q", im.id, l.From[0])
				}
			}
		}
	}

	return lessons, tour, other, gbe, nil
}

// finish applies the overlay's edits to the imported lesson l, makes it an
// exercise when its code has tests and merges the overlay's lesson.json.
func finish(cfg config, l imported) error {
	overlay := filepath.Join(cfg.overlay, filepath.FromSlash(l.id))

	if err := applyEdits(filepath.Join(overlay, "edits.json"), l.dir); err != nil {
		return err
	}

	if l.practice {
		if err := noteTestNames(l.dir); err != nil {
			return err
		}
	}

	if err := markExercise(l.dir); err != nil {
		return err
	}

	return mergeMeta(filepath.Join(overlay, "lesson.json"), l.dir)
}

// copyOverlay copies overlay/<chapter>/<lesson>/<path> over the imported
// lesson chapter/lesson. Files at the top of the overlay, such as the go.mod
// that keeps the go tool out of it, are not lesson files.
func copyOverlay(overlay, out string, lessons []imported) error {
	ids := map[string]bool{}
	for _, l := range lessons {
		ids[l.id] = true
	}

	err := filepath.WalkDir(overlay, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		rel, err := filepath.Rel(overlay, name)
		if err != nil {
			return err
		}

		parts := strings.SplitN(filepath.ToSlash(rel), "/", 3)
		if len(parts) == 1 {
			return nil
		}

		if len(parts) < 3 || !ids[parts[0]+"/"+parts[1]] {
			return fmt.Errorf("overlay file %s is not inside an imported lesson's directory", rel)
		}

		switch parts[2] {
		case "lesson.json", "intro.md", "edits.json":
			return nil // merged by mergeMeta, read into the lesson text or applied by applyEdits
		}

		data, err := readFile(name)
		if err != nil {
			return err
		}

		return writeFile(filepath.Join(out, filepath.FromSlash(rel)), data)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}

// edit replaces Old with New in File, a path inside the lesson's directory.
type edit struct {
	File string `json:"file"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// applyEdits applies the overlay's edits.json, when there is one, to the
// imported lesson in dir. It fixes a few lines of an upstream file without
// copying the whole file into the overlay. Each Old must occur exactly once,
// so a change upstream that moves the text stops the import instead of
// dropping the fix.
func applyEdits(overlay, dir string) error {
	data, err := readFile(overlay)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	var edits []edit

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&edits); err != nil {
		return fmt.Errorf("%s: %w", overlay, err)
	}

	for i, e := range edits {
		if !filepath.IsLocal(filepath.FromSlash(e.File)) || e.Old == "" {
			return fmt.Errorf("%s: edit %d: want a file inside the lesson and a non-empty old text", overlay, i)
		}

		name := filepath.Join(dir, filepath.FromSlash(e.File))

		data, err := readFile(name)
		if err != nil {
			return fmt.Errorf("%s: edit %d: %w", overlay, i, err)
		}

		if n := strings.Count(string(data), e.Old); n != 1 {
			return fmt.Errorf("%s: edit %d: the old text occurs %d times in %s, want once", overlay, i, n, e.File)
		}

		if err := writeFile(name, []byte(strings.Replace(string(data), e.Old, e.New, 1))); err != nil {
			return err
		}
	}

	return nil
}

// mergeMeta merges the overlay's lesson.json, when there is one, into the
// imported lesson.json key by key, so the overlay can add fields such as an
// exit status without restating the source links. A null value removes the
// key.
func mergeMeta(overlay, dir string) error {
	data, err := readFile(overlay)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	var extra map[string]any
	if err := json.Unmarshal(data, &extra); err != nil {
		return fmt.Errorf("%s: %w", overlay, err)
	}

	name := filepath.Join(dir, "lesson.json")

	if data, err = readFile(name); err != nil {
		return err
	}

	var meta map[string]any
	if err := json.Unmarshal(data, &meta); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	for k, v := range extra {
		if v == nil {
			delete(meta, k)
		} else {
			meta[k] = v
		}
	}

	return writeJSON(name, meta)
}

// markExercise turns a lesson whose code has tests into an exercise. An
// exercise's starting code may not build; that is not an expectation.
func markExercise(dir string) error {
	tests, err := filepath.Glob(filepath.Join(dir, "code", "*_test.go"))
	if err != nil || len(tests) == 0 {
		return err
	}

	name := filepath.Join(dir, "lesson.json")

	data, err := readFile(name)
	if err != nil {
		return err
	}

	var meta map[string]any
	if err := json.Unmarshal(data, &meta); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	meta["kind"] = "exercise"
	delete(meta, "expect")

	return writeJSON(name, meta)
}

func writeJSON(name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	return writeFile(name, append(data, '\n'))
}

func writeFile(name string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}

	return os.WriteFile(name, data, 0o600)
}

// readFile reads upstream checkouts, the overlay and the content directory
// given on the command line.
func readFile(name string) ([]byte, error) {
	return os.ReadFile(name) //nolint:gosec // G304: paths come from the developer's command-line flags and course.json
}

// importOther builds lessons from Go by Example examples and at most one
// Exercism exercise. With an exercise the lesson is that exercise, and the
// examples are its explanation; without one, the lesson's program runs the
// examples.
func importOther(cfg config, lessons []imported, up upstream) error {
	for _, l := range lessons {
		if err := up.load(cfg, l.from); err != nil {
			return err
		}

		if err := importLesson(cfg, l, up); err != nil {
			return fmt.Errorf("%s: %w", l.id, err)
		}
	}

	return nil
}

// upstream holds what the importers read once: the Go by Example names, the
// Exercism track and the course lessons that teach Learn Go with Tests
// chapters and Go by Example examples.
type upstream struct {
	names       map[string]string
	track       *trackConfig
	lgwtLessons map[string]string
	gbeLessons  map[string]string
}

// load reads what the sources in from need and has not been read yet.
func (u *upstream) load(cfg config, from []string) error {
	for _, f := range from {
		kind, _, _ := strings.Cut(f, ":")

		switch {
		case kind == "gobyexample" && u.names == nil:
			names, err := gbeNames(filepath.Join(cfg.src, "gobyexample"))
			if err != nil {
				return err
			}

			u.names = names
		case kind == "exercism" && u.track == nil:
			track, err := readTrack(filepath.Join(cfg.src, "exercism"))
			if err != nil {
				return err
			}

			u.track = track
		}
	}

	return nil
}

// lessonParts is the upstream material of one lesson.
type lessonParts struct {
	examples []*gbeExample
	exercise *exercise
	chapters []*lgwtChapter
}

func loadParts(cfg config, from []string, up upstream) (lessonParts, error) {
	var p lessonParts

	for _, f := range from {
		kind, key, _ := strings.Cut(f, ":")

		switch kind {
		case "gobyexample":
			e, err := loadExample(filepath.Join(cfg.src, "gobyexample"), up.names, key)
			if err != nil {
				return p, err
			}

			p.examples = append(p.examples, e)
		case "exercism":
			if p.exercise != nil {
				return p, errors.New("a lesson takes one Exercism exercise")
			}

			e, err := loadExercise(filepath.Join(cfg.src, "exercism"), up.track, key)
			if err != nil {
				return p, err
			}

			p.exercise = e
		case "lgwt":
			c, err := loadChapter(filepath.Join(cfg.src, "learn-go-with-tests"), key, cfg.commits["learn-go-with-tests"], up.lgwtLessons)
			if err != nil {
				return p, err
			}

			p.chapters = append(p.chapters, c)
		default:
			return p, fmt.Errorf("%q cannot be combined with Go by Example, Exercism or Learn Go with Tests", f)
		}
	}

	if slices.ContainsFunc(p.chapters, (*lgwtChapter).hasCode) && (p.exercise != nil || len(p.examples) > 0) {
		return p, errors.New("a Learn Go with Tests exercise is a lesson of its own")
	}

	return p, nil
}

// text is the lesson text: each example, under its name when there are
// several, then the exercise. intro is the overlay's intro.md, if any.
func (p lessonParts) text(intro string) (string, error) {
	var b strings.Builder

	for _, e := range p.examples {
		if len(p.examples) > 1 {
			b.WriteString("## " + e.name + "\n\n")
		}

		t, err := e.text()
		if err != nil {
			return "", err
		}

		b.WriteString(t + "\n")
	}

	if p.exercise != nil {
		t, err := p.exercise.text(len(p.examples) > 0, intro)
		if err != nil {
			return "", err
		}

		b.WriteString(t + "\n")
	}

	for _, c := range p.chapters {
		level := 0

		if len(p.examples) > 0 || p.exercise != nil {
			b.WriteString("## " + c.title + "\n\n")

			level = 1
		}

		t, err := c.text(level)
		if err != nil {
			return "", err
		}

		b.WriteString(t + "\n\n")
	}

	return strings.TrimSpace(b.String()) + "\n", nil
}

// code is the lesson's code and solution: the exercise's when there is one,
// otherwise the examples' programs. A text lesson has none.
func (p lessonParts) code() (code, solution map[string][]byte, err error) {
	if i := slices.IndexFunc(p.chapters, (*lgwtChapter).hasCode); i >= 0 {
		return p.chapters[i].code()
	}

	switch {
	case p.exercise != nil:
		return p.exercise.code()
	case len(p.examples) == 1:
		return map[string][]byte{"main.go": p.examples[0].source}, nil, nil
	case len(p.examples) > 1:
		code, err := mergePrograms(p.examples)

		return code, nil, err
	default:
		return nil, nil, nil
	}
}

func (p lessonParts) meta(commits map[string]string) lessonJSON {
	m := lessonJSON{Kind: "text"}

	for _, e := range p.examples {
		m.Kind = "example"
		m.Sources = append(m.Sources, e.sourceLink(commits["gobyexample"]))
	}

	if p.exercise != nil {
		m.Kind = "exercise"
		m.Sources = append(m.Sources, p.exercise.source(commits["exercism"]))
		m.ReadOnly = p.exercise.readOnly()
	}

	for _, c := range p.chapters {
		if c.hasCode() {
			m.Kind = "exercise"
		}

		m.Sources = append(m.Sources, c.source())
	}

	switch {
	case len(p.examples) > 0:
		m.Title = p.examples[0].name
	case p.exercise != nil:
		m.Title = p.exercise.name
	default:
		m.Title = p.chapters[0].title
	}

	return m
}

func importLesson(cfg config, l imported, up upstream) error {
	p, err := loadParts(cfg, l.from, up)
	if err != nil {
		return err
	}

	intro, err := readFile(filepath.Join(cfg.overlay, filepath.FromSlash(l.id), "intro.md"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	text, err := p.text(string(intro))
	if err != nil {
		return err
	}

	text = fixLinks(text, linkResolver{self: l.id, gbe: up.gbeLessons}.resolve)

	code, solution, err := p.code()
	if err != nil {
		return err
	}

	if err := os.RemoveAll(l.dir); err != nil {
		return err
	}

	if err := writeJSON(filepath.Join(l.dir, "lesson.json"), p.meta(cfg.commits)); err != nil {
		return err
	}

	if err := writeFile(filepath.Join(l.dir, "lesson.md"), []byte(text)); err != nil {
		return err
	}

	for dir, files := range map[string]map[string][]byte{"code": code, "solution": solution} {
		for name, data := range files {
			if err := writeFile(filepath.Join(l.dir, dir, name), data); err != nil {
				return err
			}
		}
	}

	return nil
}

// lessonJSON is lesson.json as the importer writes it. The fields are in
// alphabetical order, the order the overlay merge writes them back in.
type lessonJSON struct {
	Expect     string       `json:"expect,omitempty"`
	Kind       string       `json:"kind"`
	ReadOnly   []string     `json:"readOnly,omitempty"`
	References []reference  `json:"references,omitempty"`
	Sources    []sourceLink `json:"sources"`
	Title      string       `json:"title"`
}

// sourceLink is a lesson's link to the material it was built from.
type sourceLink struct {
	License string `json:"license"`
	Title   string `json:"title"`
	URL     string `json:"url"`
}
