// Command importtour converts A Tour of Go (golang.org/x/website,
// _content/tour) into course chapters, then copies the course's own
// additions from the overlay directory over them.
//
//	go run ./tools/importtour -tour PATH/_content/tour -helpers PATH/golang-tour -out _content
//
// It rewrites only the chapters it owns and leaves other chapters alone.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// chapters are the Tour articles in Tour order. The slug is the Tour's own,
// so lesson URLs map to go.dev/tour/<slug>/<n>.
var chapters = []string{"welcome", "basics", "flowcontrol", "moretypes", "methods", "generics", "concurrency"}

const (
	part    = "A Tour of Go"
	license = "BSD-3-Clause"
)

// helpers are the golang.org/x/tour packages the Tour's exercises import.
// Lessons get a copy as a read-only subpackage of module "lesson".
var helpers = []string{"pic", "reader", "tree", "wc"}

func main() {
	tour := flag.String("tour", "", "path to golang.org/x/website _content/tour")
	helperRoot := flag.String("helpers", "", "path to a golang.org/x/tour checkout")
	out := flag.String("out", "_content", "course content directory")
	overlay := flag.String("overlay", "tools/importtour/overlay", "course additions copied over the import")
	examples := flag.String("examples", "tools/importtour/gobyexample.json", "Go by Example pages per lesson ID")

	flag.Parse()

	if *tour == "" || *helperRoot == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*tour, *helperRoot, *out, *overlay, *examples); err != nil {
		fmt.Fprintln(os.Stderr, "importtour:", err)
		os.Exit(1)
	}
}

// reference is a link added to an imported lesson.
type reference struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func run(tour, helperRoot, out, overlay, examples string) error {
	ids := map[string]string{} // "chapter/n" -> lesson ID

	data, err := readFile(examples)
	if err != nil {
		return err
	}

	refs := map[string][]reference{}
	if err := json.Unmarshal(data, &refs); err != nil {
		return fmt.Errorf("%s: %w", examples, err)
	}

	for i, ch := range chapters {
		dir := filepath.Join(out, fmt.Sprintf("%02d-%s", i+1, ch))
		if err := os.RemoveAll(dir); err != nil {
			return err
		}

		slugs, err := importChapter(tour, helperRoot, ch, dir, refs)
		if err != nil {
			return fmt.Errorf("%s: %w", ch, err)
		}

		for n, slug := range slugs {
			ids[fmt.Sprintf("%s/%d", ch, n+1)] = ch + "/" + slug
			delete(refs, ch+"/"+slug)
		}

		if err := copyOverlay(filepath.Join(overlay, ch), dir); err != nil {
			return fmt.Errorf("%s overlay: %w", ch, err)
		}

		if err := markExercises(dir); err != nil {
			return fmt.Errorf("%s: %w", ch, err)
		}
	}

	for id := range refs {
		return fmt.Errorf("%s: no imported lesson %s", examples, id)
	}

	return linkLessons(out, ids)
}

var tourLink = regexp.MustCompile(`\]\(https://go\.dev/tour/([a-z]+/[0-9]+)\)`)

// linkLessons points links to Tour slides at the course's own lessons.
func linkLessons(out string, ids map[string]string) error {
	for i, ch := range chapters {
		files, err := filepath.Glob(filepath.Join(out, fmt.Sprintf("%02d-%s", i+1, ch), "*", "lesson.md"))
		if err != nil {
			return err
		}

		for _, name := range files {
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
	}

	return nil
}

// markExercises turns every lesson whose code has tests into an exercise.
// An exercise's starting code may not build; that is not an expectation.
func markExercises(chapterDir string) error {
	tests, err := filepath.Glob(filepath.Join(chapterDir, "*", "code", "*_test.go"))
	if err != nil {
		return err
	}

	done := map[string]bool{}

	for _, t := range tests {
		lesson := filepath.Dir(filepath.Dir(t))
		if done[lesson] {
			continue
		}

		done[lesson] = true
		name := filepath.Join(lesson, "lesson.json")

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

		if err := writeJSON(name, meta); err != nil {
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

// importChapter writes one Tour article and returns its lesson slugs in order.
func importChapter(tour, helperRoot, ch, dir string, refs map[string][]reference) ([]string, error) {
	title, slides, err := parseArticle(filepath.Join(tour, ch+".article"))
	if err != nil {
		return nil, err
	}

	if err := writeJSON(filepath.Join(dir, "chapter.json"), map[string]string{"title": title, "part": part}); err != nil {
		return nil, err
	}

	seen := map[string]int{}
	slugs := make([]string, 0, len(slides))

	for n, s := range slides {
		slug := slugify(s.title)
		if seen[slug]++; seen[slug] > 1 {
			slug = fmt.Sprintf("%s-%d", slug, seen[slug])
		}

		ldir := filepath.Join(dir, fmt.Sprintf("%02d-%s", n+1, slug))
		if err := writeLesson(tour, helperRoot, ch, title, n+1, s, ldir, refs[ch+"/"+slug]); err != nil {
			return nil, fmt.Errorf("slide %d %q: %w", n+1, s.title, err)
		}

		slugs = append(slugs, slug)
	}

	return slugs, nil
}

func writeLesson(tour, helperRoot, ch, chapterTitle string, n int, s slide, dir string, refs []reference) error {
	kind := "text"
	if s.play != "" {
		kind = "example"
	}

	meta := map[string]any{
		"title": s.title,
		"kind":  kind,
		"sources": []map[string]string{{
			"title":   fmt.Sprintf("A Tour of Go: %s, %s", chapterTitle, s.title),
			"url":     fmt.Sprintf("https://go.dev/tour/%s/%d", ch, n),
			"license": license,
		}},
	}
	if len(refs) > 0 {
		meta["references"] = refs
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
		meta["expect"] = expect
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
// nobuild shows a compile error on purpose, norun panics or never ends.
func stripBuildLine(code string) (string, string) {
	first, rest, _ := strings.Cut(code, "\n")
	if !strings.HasPrefix(first, "//go:build ") || !strings.HasSuffix(first, "OMIT") {
		return code, ""
	}

	expect := ""

	switch {
	case strings.Contains(first, "nobuild"):
		expect = "build-error"
	case strings.Contains(first, "norun"):
		expect = "no-run"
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

func copyOverlay(src, dst string) error {
	err := filepath.WalkDir(src, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		rel, err := filepath.Rel(src, name)
		if err != nil {
			return err
		}

		target, err := overlayTarget(dst, rel)
		if err != nil {
			return err
		}

		data, err := readFile(name)
		if err != nil {
			return err
		}

		return writeFile(target, data)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}

// overlayTarget maps "<lesson-slug>/<path>" in the overlay to the imported
// lesson directory "NN-<lesson-slug>/<path>".
func overlayTarget(chapterDir, rel string) (string, error) {
	slug, rest, ok := strings.Cut(filepath.ToSlash(rel), "/")
	if !ok {
		return "", fmt.Errorf("overlay file %s is not inside a lesson directory", rel)
	}

	matches, err := filepath.Glob(filepath.Join(chapterDir, "[0-9][0-9]-"+slug))
	if err != nil {
		return "", err
	}

	if len(matches) != 1 {
		return "", fmt.Errorf("overlay lesson %q matches %d imported lessons", slug, len(matches))
	}

	return filepath.Join(matches[0], filepath.FromSlash(rest)), nil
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
// tab-indented preformatted blocks.
func toMarkdown(lines []string) string {
	var b strings.Builder

	inCode := false

	for i, line := range lines {
		indented := strings.HasPrefix(line, "\t")
		if indented && !inCode {
			b.WriteString("```\n")

			inCode = true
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
			b.WriteString(strings.TrimPrefix(line, "\t"))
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
			return strings.HasPrefix(l, "\t")
		}
	}

	return false
}

var (
	presentLink = regexp.MustCompile(`\[\[([^\]]+)\](?:\[([^\]]+)\])?\]`)
	// A link may hold spaces and sit inside a word: "([[url][the slides]])".
	token = regexp.MustCompile(`[^\s\[]*\[\[[^\]]+\](?:\[[^\]]+\])?\][^\s]*|\s+|[^\s]+`)
)

// inline converts present inline markup in one line: [[url][text]] links and
// _italic_, *bold*, `code` words, where an interior marker means a space.
func inline(line string) string {
	var b strings.Builder

	for _, tok := range token.FindAllString(line, -1) {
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

// readFile reads from the Tour checkout or the overlay given on the command line.
func readFile(name string) ([]byte, error) {
	return os.ReadFile(name) //nolint:gosec // G304: paths come from the developer's command-line flags
}
