package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Go by Example: github.com/mmcgrana/gobyexample. A lesson lists one or more
// examples as "gobyexample:<id>"; several examples make one lesson whose
// program runs them in order.

const gbeLicense = "CC BY 3.0"

type gbeExample struct {
	id, name string
	source   []byte // the .go file
	goSegs   []seg
	shSegs   []seg
}

// seg is a run of prose and the code after it, as the Go by Example site
// shows them side by side.
type seg struct {
	docs, code string
}

func (e *gbeExample) sourceLink(commit string) sourceLink {
	return sourceLink{
		Title:   "Go by Example: " + e.name,
		URL:     "https://github.com/mmcgrana/gobyexample/tree/" + commit + "/examples/" + e.id,
		License: gbeLicense,
	}
}

// gbeNames maps example IDs to names, as listed in examples.txt.
func gbeNames(root string) (map[string]string, error) {
	data, err := readFile(filepath.Join(root, "examples.txt"))
	if err != nil {
		return nil, err
	}

	names := map[string]string{}

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		names[gbeID(line)] = line
	}

	return names, nil
}

var dashes = regexp.MustCompile(`-+`)

// gbeID is the site's ID for an example name, as its generator computes it.
func gbeID(name string) string {
	id := strings.ToLower(name)
	id = strings.ReplaceAll(id, " ", "-")
	id = strings.ReplaceAll(id, "/", "-")
	id = strings.ReplaceAll(id, "'", "")

	return dashes.ReplaceAllString(id, "-")
}

func loadExample(root string, names map[string]string, id string) (*gbeExample, error) {
	name, ok := names[id]
	if !ok {
		return nil, fmt.Errorf("no example %q in Go by Example", id)
	}

	dir := filepath.Join(root, "examples", id)

	source, err := readFile(filepath.Join(dir, id+".go"))
	if err != nil {
		return nil, err
	}

	sh, err := readFile(filepath.Join(dir, id+".sh"))
	if err != nil {
		return nil, err
	}

	return &gbeExample{id: id, name: name, source: source, goSegs: parseSegs(string(source)), shSegs: parseSegs(string(sh))}, nil
}

var docsLine = regexp.MustCompile(`^(\s*(//|#)\s|\s*//$)`)

// parseSegs splits a source file into prose and code the way the Go by
// Example generator does: comment lines are prose, other lines code, and a
// blank line ends a segment.
func parseSegs(source string) []seg {
	var segs []seg

	last := ""

	for line := range strings.SplitSeq(strings.TrimRight(source, "\n"), "\n") {
		if line == "" {
			last = ""
			continue
		}

		if docsLine.MatchString(line) {
			text := docsLine.ReplaceAllString(line, "")
			if last == "" || (last != "docs" && segs[len(segs)-1].docs != "") {
				segs = append(segs, seg{docs: text})
			} else {
				segs[len(segs)-1].docs += "\n" + text
			}

			last = "docs"

			continue
		}

		if last == "" || (last != "code" && segs[len(segs)-1].code != "") {
			segs = append(segs, seg{code: line})
		} else if s := &segs[len(segs)-1]; s.code == "" {
			s.code = line
		} else {
			s.code += "\n" + line
		}

		last = "code"
	}

	return segs
}

var (
	htmlLink = regexp.MustCompile(`<a href="([^"]+)">(.*?)</a>`)
	htmlEm   = regexp.MustCompile(`<em>(.*?)</em>`)
	htmlCode = regexp.MustCompile(`<code>(.*?)</code>`)
	htmlTag  = regexp.MustCompile(`</?[a-z]+[ >]`)
	codeSpan = regexp.MustCompile("`[^`]*`")
)

// markdownDocs turns the few HTML tags Go by Example prose uses into
// Markdown, because lesson text is rendered without raw HTML.
func markdownDocs(docs string) (string, error) {
	docs = htmlEm.ReplaceAllString(docs, "*$1*")
	docs = htmlCode.ReplaceAllString(docs, "`$1`")
	docs = htmlLink.ReplaceAllString(docs, "[$2]($1)")

	if tag := htmlTag.FindString(codeSpan.ReplaceAllString(docs, "")); tag != "" {
		return "", fmt.Errorf("prose has HTML the importer does not convert: %s", tag)
	}

	return docs, nil
}

// runLine is the command that runs an example under the name of its file on
// the site, which the lesson does not have.
var runLine = regexp.MustCompile(`^\$ go run [a-z0-9-]+\.go *\n`)

// session renders a shell session. One that only runs the example becomes what
// the program prints; "exit status" is printed by go run, so it keeps the
// command.
func session(code string) string {
	out := runLine.ReplaceAllString(code, "")
	if out == code || strings.Contains("\n"+out, "\nexit status ") || strings.Contains("\n"+out, "\n$ ") {
		return "```\n" + code + "\n```\n\n"
	}

	return "The program prints:\n\n```\n" + out + "\n```\n\n"
}

// text renders the example as lesson text: prose and code as on the site,
// then the shell session that runs it. The site shows code beside the prose;
// in one column, code that follows code without prose between joins one
// block, and each block loses the indentation all its lines share.
func (e *gbeExample) text() (string, error) {
	var b strings.Builder

	goBlock := func(code string) string { return "```go\n" + code + "\n```\n\n" }

	for _, part := range []struct {
		segs  []seg
		block func(code string) string
	}{{e.goSegs, goBlock}, {e.shSegs, session}} {
		for _, s := range joinCode(part.segs) {
			if s.docs != "" {
				docs, err := markdownDocs(s.docs)
				if err != nil {
					return "", fmt.Errorf("%s: %w", e.id, err)
				}

				b.WriteString(docs + "\n\n")
			}

			if code := dedent(strings.Trim(s.code, "\n")); code != "" {
				b.WriteString(part.block(code))
			}
		}
	}

	return strings.TrimSpace(b.String()) + "\n", nil
}

// joinCode appends each segment that has code but no prose to the code of the
// segment before it.
func joinCode(segs []seg) []seg {
	var out []seg

	for _, s := range segs {
		if n := len(out); s.docs == "" && n > 0 && out[n-1].code != "" {
			out[n-1].code += "\n\n" + s.code
			continue
		}

		out = append(out, s)
	}

	return out
}

// dedent removes the leading whitespace that all non-blank lines share.
func dedent(code string) string {
	lines := strings.Split(code, "\n")
	prefix, found := "", false

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		lead := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		if !found {
			prefix, found = lead, true
			continue
		}

		for !strings.HasPrefix(lead, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}

	if prefix == "" {
		return code
	}

	for i, line := range lines {
		lines[i] = strings.TrimPrefix(line, prefix)
	}

	return strings.Join(lines, "\n")
}

// exampleFunc names the function that holds an example's main in a lesson
// that runs several examples.
func exampleFunc(id string) string {
	var b strings.Builder

	b.WriteString("example")

	for word := range strings.SplitSeq(id, "-") {
		if word != "" {
			b.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}

	return b.String()
}

// mergePrograms joins several examples into one program: each example keeps
// its own file with its main renamed, and a new main.go runs them in order,
// so the overlay can replace main.go alone. A top-level declaration that two
// examples share must be the same code; the later file leaves it out.
func mergePrograms(examples []*gbeExample) (map[string][]byte, error) {
	files := map[string][]byte{}
	seen := map[string]string{} // declared name -> its code

	var main strings.Builder

	main.WriteString("package main\n\nimport \"fmt\"\n\n// main runs the examples of this lesson in order.\nfunc main() {\n")

	for i, e := range examples {
		src, err := exampleFile(e, seen)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.id, err)
		}

		files[e.id+".go"] = src

		if i > 0 {
			main.WriteString("\tfmt.Println()\n")
		}

		main.WriteString("\tfmt.Println(" + strconv.Quote("== "+e.name+" ==") + ")\n\t" + exampleFunc(e.id) + "()\n")
	}

	main.WriteString("}\n")

	src, err := format.Source([]byte(main.String()))
	if err != nil {
		return nil, err
	}

	files["main.go"] = src

	return files, nil
}

// exampleFile returns the example's file with main renamed and the
// declarations of an earlier example left out.
func exampleFile(e *gbeExample, seen map[string]string) ([]byte, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, e.id+".go", e.source, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	src := e.source
	at := func(p token.Pos) int { return fset.Position(p).Offset }

	type cut struct {
		from, to int
		with     string
	}

	var cuts []cut

	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
			cuts = append(cuts, cut{at(fn.Name.Pos()), at(fn.Name.End()), exampleFunc(e.id)})
			continue
		}

		start := d.Pos()
		if doc := declDoc(d); doc != nil {
			start = doc.Pos()
		}

		for _, name := range declNames(d) {
			// The comment above may differ; the declaration must not.
			code := string(src[at(d.Pos()):at(d.End())])

			prev, ok := seen[name]
			if !ok {
				seen[name] = code
				continue
			}

			if prev != code {
				return nil, fmt.Errorf("declares %s differently from an earlier example", name)
			}

			cuts = append(cuts, cut{at(start), at(d.End()), "// " + name + " is declared in an earlier example's file."})

			break
		}
	}

	var b bytes.Buffer

	pos := 0

	slices.SortFunc(cuts, func(a, b cut) int { return a.from - b.from })

	for _, c := range cuts {
		if c.from < pos {
			return nil, errors.New("overlapping declarations")
		}

		b.Write(src[pos:c.from])
		b.WriteString(c.with)
		pos = c.to
	}

	b.Write(src[pos:])

	return format.Source(b.Bytes())
}

func declDoc(d ast.Decl) *ast.CommentGroup {
	switch d := d.(type) {
	case *ast.FuncDecl:
		return d.Doc
	case *ast.GenDecl:
		return d.Doc
	}

	return nil
}

func declNames(d ast.Decl) []string {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Recv != nil {
			return nil // methods go with their type
		}

		return []string{d.Name.Name}
	case *ast.GenDecl:
		var names []string

		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				names = append(names, s.Name.Name)
			case *ast.ValueSpec:
				for _, n := range s.Names {
					names = append(names, n.Name)
				}
			}
		}

		return names
	}

	return nil
}
