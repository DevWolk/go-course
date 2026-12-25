package content

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
)

var slugName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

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
