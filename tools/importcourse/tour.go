package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A Tour of Go: slides come from golang.org/x/website (_content/tour), the
// helper packages its exercises import from golang.org/x/tour. A lesson is
// "tour:<article>/<slide-slug>" in course.json.

const tourLicense = "BSD-3-Clause"

// helpers are the golang.org/x/tour packages the Tour's exercises import.
// Lessons get a copy as a read-only subpackage of module "lesson".
var helpers = []string{"pic", "reader", "tree", "wc"}

// reference is a link added to an imported lesson.
type reference struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// article is one parsed Tour article.
type article struct {
	title  string
	slides []slide
	slugs  []string       // slide slugs in order
	index  map[string]int // slug -> slide index
}

func loadArticle(tour, name string) (*article, error) {
	title, slides, err := parseArticle(filepath.Join(tour, name+".article"))
	if err != nil {
		return nil, err
	}

	a := &article{title: title, slides: slides, index: map[string]int{}}
	seen := map[string]int{}

	for n, s := range slides {
		slug := slugify(s.title)
		if seen[slug]++; seen[slug] > 1 {
			slug = fmt.Sprintf("%s-%d", slug, seen[slug])
		}

		a.slugs = append(a.slugs, slug)
		a.index[slug] = n
	}

	return a, nil
}

// importTour writes the Tour lessons and returns the course lesson ID of
// each slide it imported, by "article/n" as in go.dev/tour/article/n.
func importTour(cfg config, lessons []imported) (map[string]string, error) {
	data, err := readFile(cfg.tourRefs)
	if err != nil {
		return nil, err
	}

	refs := map[string][]reference{}
	if err := json.Unmarshal(data, &refs); err != nil {
		return nil, fmt.Errorf("%s: %w", cfg.tourRefs, err)
	}

	tour := filepath.Join(cfg.src, "website", "_content", "tour")
	helperRoot := filepath.Join(cfg.src, "tour")
	articles := map[string]*article{}
	ids := map[string]string{}

	for _, l := range lessons {
		if len(l.from) != 1 {
			return nil, fmt.Errorf("%s: a Tour lesson is built from one slide", l.id)
		}

		name, slug, ok := strings.Cut(strings.TrimPrefix(l.from[0], "tour:"), "/")
		if !ok {
			return nil, fmt.Errorf("%s: %q is not tour:<article>/<slide>", l.id, l.from[0])
		}

		a := articles[name]
		if a == nil {
			if a, err = loadArticle(tour, name); err != nil {
				return nil, fmt.Errorf("%s: %w", l.id, err)
			}

			articles[name] = a
		}

		n, ok := a.index[slug]
		if !ok {
			return nil, fmt.Errorf("%s: article %s has no slide %q", l.id, name, slug)
		}

		if err := os.RemoveAll(l.dir); err != nil {
			return nil, err
		}

		if err := writeLesson(tour, helperRoot, name, a.title, n+1, a.slides[n], l.dir, refs[l.id]); err != nil {
			return nil, fmt.Errorf("%s: %w", l.id, err)
		}

		delete(refs, l.id)

		ids[fmt.Sprintf("%s/%d", name, n+1)] = l.id
	}

	for id := range refs {
		return nil, fmt.Errorf("%s: no imported Tour lesson %s", cfg.tourRefs, id)
	}

	return ids, nil
}

var tourLink = regexp.MustCompile(`\]\(https://go\.dev/tour/([a-z]+/[0-9]+)\)`)

// linkTourSlides points links to imported Tour slides at the course's own
// lessons.
func linkTourSlides(lessons []imported, ids map[string]string) error {
	for _, l := range lessons {
		name := filepath.Join(l.dir, "lesson.md")

		data, err := readFile(name)
		if err != nil {
			return err
		}

		linked := tourLink.ReplaceAllStringFunc(string(data), func(m string) string {
			if id, ok := ids[tourLink.FindStringSubmatch(m)[1]]; ok {
				return "](#/" + id + ")"
			}

			return m
		})

		if err := writeFile(name, []byte(linked)); err != nil {
			return err
		}
	}

	return nil
}

type slide struct {
	title string
	lines []string
	play  string
}

func writeLesson(tour, helperRoot, ch, chapterTitle string, n int, s slide, dir string, refs []reference) error {
	kind := "text"
	if s.play != "" {
		kind = "example"
	}

	meta := lessonJSON{
		Title: s.title,
		Kind:  kind,
		Sources: []sourceLink{{
			Title:   fmt.Sprintf("A Tour of Go: %s, %s", chapterTitle, s.title),
			URL:     fmt.Sprintf("https://go.dev/tour/%s/%d", ch, n),
			License: tourLicense,
		}},
		References: refs,
	}

	if err := writeJSON(filepath.Join(dir, "lesson.json"), meta); err != nil {
		return err
	}

	if err := writeFile(filepath.Join(dir, "lesson.md"), []byte(toMarkdown(s.lines))); err != nil {
		return err
	}

	if s.play == "" {
		return nil
	}

	src, err := readFile(filepath.Join(tour, filepath.FromSlash(s.play)))
	if err != nil {
		return err
	}

	code, expect := stripBuildLine(string(src))
	if expect != "" {
		meta.Expect = expect
		if err := writeJSON(filepath.Join(dir, "lesson.json"), meta); err != nil {
			return err
		}
	}

	for _, h := range helpers {
		old := `"golang.org/x/tour/` + h + `"`
		if !strings.Contains(code, old) {
			continue
		}

		code = strings.ReplaceAll(code, old, `"lesson/`+h+`"`)
		if err := copyHelper(filepath.Join(helperRoot, h), filepath.Join(dir, "code", h)); err != nil {
			return err
		}
	}

	if strings.Contains(code, "golang.org/x/") {
		return errors.New("imports a module outside the standard library")
	}

	return writeFile(filepath.Join(dir, "code", "main.go"), []byte(code))
}

// stripBuildLine removes the Tour's "//go:build OMIT" line, which hides a
// file from the go tool, and reports what its tags mean for an example:
// nobuild shows a compile error on purpose. norun (the program panics or
// never ends) says nothing about how: the overlay gives such a lesson its
// exit status or a program that ends.
func stripBuildLine(code string) (string, string) {
	first, rest, _ := strings.Cut(code, "\n")
	if !strings.HasPrefix(first, "//go:build ") || !strings.HasSuffix(first, "OMIT") {
		return code, ""
	}

	expect := ""
	if strings.Contains(first, "nobuild") {
		expect = "build-error"
	}

	return strings.TrimLeft(rest, "\n"), expect
}

// copyHelper copies a helper package without its tests.
func copyHelper(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}

		data, err := readFile(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}

		// Drop the "// import" comment that pins the package's original path.
		data = importComment.ReplaceAll(data, []byte("$1"))
		if strings.Contains(string(data), "golang.org/x/") {
			return fmt.Errorf("%s imports a module outside the standard library", e.Name())
		}

		if err := writeFile(filepath.Join(dst, e.Name()), data); err != nil {
			return err
		}
	}

	return nil
}

// parseArticle reads a present-format article: a title line, header lines
// up to the first blank line after the authors, then "* Title" slides.
func parseArticle(name string) (string, []slide, error) {
	data, err := readFile(name)
	if err != nil {
		return "", nil, err
	}

	var (
		title  string
		slides []slide
	)

	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := sc.Text()

		switch {
		case title == "":
			title = strings.TrimSuffix(strings.TrimSpace(line), ".")
		case strings.HasPrefix(line, "* "):
			slides = append(slides, slide{title: strings.TrimSpace(line[2:])})
		case len(slides) == 0:
			// header: subtitle and authors
		case strings.HasPrefix(line, ".play "):
			fields := strings.Fields(line)
			slides[len(slides)-1].play = fields[len(fields)-1]
		case strings.HasPrefix(line, "#appengine:"):
			// Text for the hosted Tour only; this course always runs locally.
		case strings.HasPrefix(line, ".image ") || strings.HasPrefix(line, ".html "):
			// Images and raw HTML stay in the original; the source link points there.
		default:
			s := &slides[len(slides)-1]
			s.lines = append(s.lines, line)
		}
	}

	return title, slides, sc.Err()
}

var (
	nonSlug       = regexp.MustCompile(`[^a-z0-9]+`)
	importComment = regexp.MustCompile(`(?m)^(package \w+) // import "[^"]+"`)
)

func slugify(title string) string {
	s := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if s == "" {
		return "slide"
	}

	return s
}

// toMarkdown converts present body text: paragraphs, "- " lists, and
// preformatted blocks, whose lines are indented with tabs or spaces.
func toMarkdown(lines []string) string {
	var b strings.Builder

	inCode := false
	prefix := "" // the indentation of the block's first line

	for i, line := range lines {
		indented := isIndented(line)
		if indented && !inCode {
			b.WriteString("```\n")

			inCode = true
			prefix = line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		}

		if inCode && !indented && strings.TrimSpace(line) == "" && nextIndented(lines, i) {
			b.WriteString("\n")
			continue
		}

		if inCode && !indented {
			b.WriteString("```\n")

			inCode = false
		}

		if inCode {
			b.WriteString(strings.TrimPrefix(line, prefix))
			b.WriteString("\n")

			continue
		}

		if item, ok := strings.CutPrefix(line, "- "); ok {
			b.WriteString("- " + inline(item) + "\n")
			continue
		}

		b.WriteString(inline(line) + "\n")
	}

	if inCode {
		b.WriteString("```\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func nextIndented(lines []string, i int) bool {
	for _, l := range lines[i+1:] {
		if strings.TrimSpace(l) != "" {
			return isIndented(l)
		}
	}

	return false
}

// isIndented reports whether a line of present text is preformatted.
func isIndented(line string) bool {
	return strings.TrimSpace(line) != "" && (line[0] == '\t' || line[0] == ' ')
}

var (
	presentLink = regexp.MustCompile(`\[\[([^\]]+)\](?:\[([^\]]+)\])?\]`)
	// A link may hold spaces and sit inside a word: "([[url][the slides]])".
	presentToken = regexp.MustCompile(`[^\s\[]*\[\[[^\]]+\](?:\[[^\]]+\])?\][^\s]*|\s+|[^\s]+`)
)

// inline converts present inline markup in one line: [[url][text]] links and
// _italic_, *bold*, `code` words, where an interior marker means a space.
func inline(line string) string {
	var b strings.Builder

	for _, tok := range presentToken.FindAllString(line, -1) {
		switch {
		case strings.TrimSpace(tok) == "":
			b.WriteString(tok)
		case strings.Contains(tok, "[["):
			b.WriteString(linkedWord(tok))
		default:
			b.WriteString(styleWord(tok))
		}
	}

	return b.String()
}

// linkedWord converts the present links inside one word, such as
// "([[url][slides]])", and styles the text around them.
func linkedWord(word string) string {
	var b strings.Builder

	last := 0

	for _, m := range presentLink.FindAllStringSubmatchIndex(word, -1) {
		b.WriteString(styleWord(word[last:m[0]]))

		url, text := absURL(word[m[2]:m[3]]), ""
		if m[4] >= 0 {
			text = word[m[4]:m[5]]
		}

		b.WriteString(link(url, text))

		last = m[1]
	}

	b.WriteString(styleWord(word[last:]))

	return b.String()
}

// link writes a Markdown link. Links that drive the Tour's own page become
// plain text.
func link(url, text string) string {
	switch {
	case strings.HasPrefix(url, "javascript:") || url == "https://go.dev/tour/list":
		return inlineWords(text)
	case text == "":
		return "<" + url + ">"
	default:
		return "[" + inlineWords(text) + "](" + url + ")"
	}
}

func inlineWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		words[i] = styleWord(w)
	}

	return strings.Join(words, " ")
}

func absURL(u string) string {
	if strings.HasPrefix(u, "/") {
		return "https://go.dev" + u
	}

	return u
}

// styleWord applies present's font rule to one word: an opening marker at the
// start (or after punctuation) and the same marker at the end (or before
// punctuation).
func styleWord(word string) string {
	if word == "" {
		return ""
	}

	first := strings.IndexAny(word, "_*`")
	if first < 0 || len(word) < 2 {
		return escape(word)
	}

	if first > 0 && !strings.ContainsRune(`("'[{`, rune(word[first-1])) {
		return escape(word)
	}

	marker := word[first]
	last := strings.LastIndexByte(word, marker)

	if last == first || (last+1 < len(word) && !strings.ContainsRune(`.,;:!?)'"]}`, rune(word[last+1]))) {
		return escape(word)
	}

	inner := word[first+1 : last]
	inner = strings.ReplaceAll(inner, string(marker)+string(marker), "\x00")
	inner = strings.ReplaceAll(inner, string(marker), " ")
	inner = strings.ReplaceAll(inner, "\x00", string(marker))

	var styled string

	switch marker {
	case '`':
		styled = "`" + inner + "`"
		if strings.Contains(inner, "`") {
			styled = "`` " + inner + " ``"
		}
	case '*':
		styled = "**" + escape(inner) + "**"
	default:
		styled = "*" + escape(inner) + "*"
	}

	return escape(word[:first]) + styled + escape(word[last+1:])
}

var mdSpecial = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `_`, `\_`, "`", "\\`", `[`, `\[`, `]`, `\]`, `<`, `\<`)

func escape(s string) string { return mdSpecial.Replace(s) }
