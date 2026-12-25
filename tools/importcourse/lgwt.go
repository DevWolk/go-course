package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/DevWolk/go-course/internal/containers/content"
)

// Learn Go with Tests: github.com/quii/learn-go-with-tests. A lesson takes a
// chapter as "lgwt:<chapter>", the name of the chapter's Markdown file
// without .md, or as "lgwt:<chapter>:<dir>" to make an exercise of the
// chapter's code in dir: its tests, a stub generated from its other files,
// and those files as the solution.

const (
	lgwtLicense = "MIT"
	lgwtRepo    = "https://github.com/quii/learn-go-with-tests/"
	lgwtBook    = "https://quii.gitbook.io/learn-go-with-tests/"
)

type lgwtChapter struct {
	name, title string
	md          string
	root        string
	codeDir     string // relative to the book's root; empty for a text lesson
	commit      string
	lessons     map[string]string // chapter name -> course lesson ID
}

func loadChapter(root, spec, commit string, lessons map[string]string) (*lgwtChapter, error) {
	name, dir, _ := strings.Cut(spec, ":")

	md, err := readFile(filepath.Join(root, name+".md"))
	if err != nil {
		return nil, err
	}

	title, _, _ := strings.Cut(string(md), "\n")
	if !strings.HasPrefix(title, "# ") {
		return nil, fmt.Errorf("%s.md does not start with a level-one heading", name)
	}

	return &lgwtChapter{
		name: name, title: strings.TrimPrefix(title, "# "), md: string(md),
		root: root, codeDir: dir, commit: commit, lessons: lessons,
	}, nil
}

func (c *lgwtChapter) hasCode() bool { return c.codeDir != "" }

func (c *lgwtChapter) source() sourceLink {
	return sourceLink{
		Title:   "Learn Go with Tests: " + c.title,
		URL:     lgwtRepo + "blob/" + c.commit + "/" + c.name + ".md",
		License: lgwtLicense,
	}
}

var (
	mdImage     = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	mdLink      = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	htmlUnderln = regexp.MustCompile(`<u>(.*?)</u>`)
)

// text returns the chapter without its title, its headings moved down by
// level. Links to chapters the course teaches point to those lessons, other
// links into the book to the pinned commit; images, which the course page
// does not load from other sites, become links.
func (c *lgwtChapter) text(level int) (string, error) {
	var b strings.Builder

	fenced := false

	for line := range strings.SplitSeq(c.md, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}

		if !fenced {
			line = mdImage.ReplaceAllString(line, "[Figure: $1]($2)")
			line = htmlUnderln.ReplaceAllString(line, "*$1*")
			line = mdLink.ReplaceAllStringFunc(line, func(m string) string {
				return "](" + c.link(m[2:len(m)-1]) + ")"
			})

			if tag := htmlTag.FindString(codeSpan.ReplaceAllString(line, "")); tag != "" {
				return "", fmt.Errorf("%s.md has HTML the importer does not convert: %s", c.name, tag)
			}
		}

		b.WriteString(line + "\n")
	}

	return demote(b.String(), level), nil
}

// link rewrites a link target of the chapter.
func (c *lgwtChapter) link(target string) string {
	for _, ref := range []string{"tree/main/", "blob/main/"} {
		if rest, ok := strings.CutPrefix(target, lgwtRepo+ref); ok {
			return lgwtRepo + ref[:5] + c.commit + "/" + rest
		}
	}

	if rest, ok := strings.CutPrefix(target, lgwtBook); ok {
		if id, ok := c.lessons[path.Base(rest)]; ok {
			return "#/" + id
		}

		return target
	}

	file, anchor, _ := strings.Cut(strings.TrimPrefix(target, "./"), "#")
	if strings.Contains(file, ":") || !strings.HasSuffix(file, ".md") {
		return target
	}

	if id, ok := c.lessons[strings.TrimSuffix(file, ".md")]; ok {
		return "#/" + id
	}

	if anchor != "" {
		anchor = "#" + anchor
	}

	return lgwtRepo + "blob/" + c.commit + "/" + file + anchor
}

// code returns the chapter's tests and a stub as the lesson's code, and the
// chapter's other files as the solution.
func (c *lgwtChapter) code() (code, solution map[string][]byte, err error) {
	dir := filepath.Join(c.root, filepath.FromSlash(c.codeDir))

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}

	code, solution = map[string][]byte{}, map[string][]byte{}

	var stubs []string

	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}

		data, err := readFile(filepath.Join(dir, name))
		if err != nil {
			return nil, nil, err
		}

		data = toMain(data)

		if strings.HasSuffix(name, "_test.go") {
			code[name] = data
			continue
		}

		stub, err := panicStub(data)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}

		solution[name], code[name] = data, stub
		stubs = append(stubs, name)
	}

	if err := zeroStubs(code, stubs); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", c.codeDir, err)
	}

	return code, solution, nil
}

// panicStub returns src with the body of every function replaced by a panic,
// for zeroStubs to turn into zero values, and without the imports only those
// bodies used.
func panicStub(src []byte) ([]byte, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "solution.go", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var b bytes.Buffer

	pos := 0

	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		b.Write(src[pos:fset.Position(fn.Body.Lbrace).Offset])
		b.WriteString("{\n\tpanic(\"TODO\")\n}")

		pos = fset.Position(fn.Body.Rbrace).Offset + 1
	}

	b.Write(src[pos:])

	return dropUnusedImports(b.Bytes())
}

// dropUnusedImports removes the imports that src does not refer to.
func dropUnusedImports(src []byte) ([]byte, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "stub.go", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	used := map[string]bool{}

	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}

		return true
	})

	var decls []ast.Decl

	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.IMPORT {
			decls = append(decls, d)
			continue
		}

		var specs []ast.Spec

		for _, s := range g.Specs {
			if is, ok := s.(*ast.ImportSpec); ok && (used[importName(is)] || importName(is) == "_") {
				specs = append(specs, s)
			}
		}

		if len(specs) > 0 {
			g.Specs = specs
			decls = append(decls, g)
		}
	}

	f.Decls = decls

	var b bytes.Buffer
	if err := format.Node(&b, fset, f); err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

// lgwtLessons maps a Learn Go with Tests chapter to the course lesson that
// teaches it: a lesson that imports the chapter, or a hand-written lesson
// whose sources link to it.
func lgwtLessons(out string, lay *content.Layout) (map[string]string, error) {
	lessons := map[string]string{}

	for _, p := range lay.Parts {
		for _, ch := range p.Chapters {
			for _, l := range ch.Lessons {
				id := ch.Slug + "/" + l.Slug

				for _, f := range l.From {
					if spec, ok := strings.CutPrefix(f, "lgwt:"); ok {
						name, _, _ := strings.Cut(spec, ":")
						lessons[name] = id
					}
				}

				if len(l.From) > 0 {
					continue
				}

				data, err := readFile(filepath.Join(out, ch.Slug, l.Slug, "lesson.json"))
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}

				if err != nil {
					return nil, err
				}

				var meta struct {
					Sources []sourceLink `json:"sources"`
				}
				if err := json.Unmarshal(data, &meta); err != nil {
					return nil, fmt.Errorf("%s: %w", id, err)
				}

				for _, s := range meta.Sources {
					if rest, ok := strings.CutPrefix(s.URL, lgwtRepo+"blob/"); ok && strings.HasSuffix(rest, ".md") {
						lessons[strings.TrimSuffix(path.Base(rest), ".md")] = id
					}
				}
			}
		}
	}

	return lessons, nil
}
