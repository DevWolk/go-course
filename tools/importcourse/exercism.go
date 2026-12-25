package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Exercism: the Go track, github.com/exercism/go. A lesson takes one
// exercise as "exercism:<slug>". Its stub and tests become the lesson's code
// in package main, its exemplar or example the solution; a main that calls the
// exercise's functions comes from the overlay.

const exercismLicense = "MIT"

type exercise struct {
	slug, name string
	kind       string // "concept" or "practice"
	dir        string
	files      struct {
		Solution []string `json:"solution"`
		Test     []string `json:"test"`
		Exemplar []string `json:"exemplar"`
		Example  []string `json:"example"`
		Editor   []string `json:"editor"`
	}
}

type trackConfig struct {
	Exercises struct {
		Concept  []trackExercise `json:"concept"`
		Practice []trackExercise `json:"practice"`
	} `json:"exercises"`
}

type trackExercise struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Difficulty int    `json:"difficulty"`
}

func readTrack(root string) (*trackConfig, error) {
	data, err := readFile(filepath.Join(root, "config.json"))
	if err != nil {
		return nil, err
	}

	var c trackConfig
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("exercism config.json: %w", err)
	}

	return &c, nil
}

func loadExercise(root string, track *trackConfig, slug string) (*exercise, error) {
	e := &exercise{slug: slug}

	for kind, list := range map[string][]trackExercise{"concept": track.Exercises.Concept, "practice": track.Exercises.Practice} {
		for _, x := range list {
			if x.Slug == slug {
				e.name, e.kind = x.Name, kind
			}
		}
	}

	if e.kind == "" {
		return nil, fmt.Errorf("the Exercism Go track has no exercise %q", slug)
	}

	e.dir = filepath.Join(root, "exercises", e.kind, slug)

	data, err := readFile(filepath.Join(e.dir, ".meta", "config.json"))
	if err != nil {
		return nil, err
	}

	var meta struct {
		Files json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("%s: %w", slug, err)
	}

	if err := json.Unmarshal(meta.Files, &e.files); err != nil {
		return nil, fmt.Errorf("%s files: %w", slug, err)
	}

	return e, nil
}

func (e *exercise) source(commit string) sourceLink {
	return sourceLink{
		Title:   "Exercism Go track: " + e.name,
		URL:     "https://github.com/exercism/go/tree/" + commit + "/exercises/" + e.kind + "/" + e.slug,
		License: exercismLicense,
	}
}

var packageClause = regexp.MustCompile(`(?m)^package [A-Za-z_][A-Za-z0-9_]*`)

// toMain puts a file of the exercise into package main.
func toMain(src []byte) []byte {
	done := false

	return packageClause.ReplaceAllFunc(src, func(m []byte) []byte {
		if done {
			return m
		}

		done = true

		return []byte("package main")
	})
}

// readOnly lists the Go files Exercism gives the learner to read but not to
// edit, such as the types the tests rely on.
func (e *exercise) readOnly() []string {
	var names []string

	for _, name := range e.files.Editor {
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && !strings.Contains(name, "/") {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	return names
}

// code returns the lesson's code files and the solution files that replace
// the stubs.
func (e *exercise) code() (code, solution map[string][]byte, err error) {
	code, solution = map[string][]byte{}, map[string][]byte{}

	names := slices.Concat(e.files.Solution, e.files.Test, e.files.Editor)

	// The test runner takes every test file, and the config does not list
	// all of them. A file behind a build tag never runs here.
	tests, err := filepath.Glob(filepath.Join(e.dir, "*_test.go"))
	if err != nil {
		return nil, nil, err
	}

	for _, name := range tests {
		data, err := readFile(name)
		if err != nil {
			return nil, nil, err
		}

		if !bytes.HasPrefix(data, []byte("//go:build")) {
			names = append(names, filepath.Base(name))
		}
	}

	slices.Sort(names)

	for _, name := range slices.Compact(names) {
		data, err := readFile(filepath.Join(e.dir, name))
		if err != nil {
			return nil, nil, err
		}

		code[name] = toMain(data)
	}

	answers := e.files.Exemplar
	if len(answers) == 0 {
		answers = e.files.Example
	}

	if len(answers) != len(e.files.Solution) {
		return nil, nil, fmt.Errorf("%s: %d stub files but %d solution files", e.slug, len(e.files.Solution), len(answers))
	}

	for i, name := range answers {
		data, err := readFile(filepath.Join(e.dir, name))
		if err != nil {
			return nil, nil, err
		}

		solution[e.files.Solution[i]] = toMain(data)
	}

	// A learning exercise may teach declaring the types it needs; a practice
	// exercise is about the code that uses them.
	if e.kind == "practice" {
		if err := declareMissing(code, e.files.Solution, solution); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", e.slug, err)
		}
	}

	// A stub that still does not type-check keeps its panics, and its lesson
	// declares that the starting code does not build.
	if err := zeroStubs(code, e.files.Solution); err != nil && !errors.Is(err, errUntyped) {
		return nil, nil, fmt.Errorf("%s: %w", e.slug, err)
	}

	tidyFiles(code, solution)

	return code, solution, nil
}

// generatorNote matches the lines that tell Exercism's maintainers how to
// regenerate a file of test cases.
var generatorNote = regexp.MustCompile(`(?m)^// (This is an auto-generated file\.|See https://github\.com/exercism/go#synchronizing-tests-and-instructions).*\n`)

// tidyFiles leaves the tests as Exercism wrote them, without the note on how to
// regenerate them; the files the learner edits and the solutions lose the
// track's stock comments and are gofmt-ed.
func tidyFiles(code, solution map[string][]byte) {
	for name, data := range code {
		if strings.HasSuffix(name, "_test.go") {
			code[name] = generatorNote.ReplaceAll(data, nil)
			continue
		}

		code[name] = tidy(data)
	}

	for name, data := range solution {
		solution[name] = tidy(data)
	}
}

// stockComment matches the comments Exercism's older stubs carry for its
// mentoring: a note that the file is a stub, requests for doc comments and
// a reminder to delete them all.
var stockComment = regexp.MustCompile(`(?m)^[ \t]*// (This is a "stub" file\.|It's not a complete solution though;|Package \w+ should have a package comment|https://golang\.org/doc/effective_go\.html|\w+ should have a comment documenting it\.|Write some code here to pass the test suite\.|Then remove all the stock comments\.|They're here to help you get started|If you leave them in, reviewers may protest!).*\n`)

// tidy drops the stock comments from a Go file and formats it. A file that
// does not parse is returned without its stock comments.
func tidy(src []byte) []byte {
	src = stockComment.ReplaceAll(src, nil)

	if out, err := format.Source(src); err == nil {
		return out
	}

	return src
}

// text returns the exercise's instructions and hints. After Go by Example
// prose they sit under an "## Exercise" heading, one level down. On their own
// they start with intro, the course's pointer to the lesson that teaches the
// concept, or with Exercism's introduction when there is none.
func (e *exercise) text(afterExamples bool, intro string) (string, error) {
	var b strings.Builder

	level := 0
	parts := []string{"instructions.md", "instructions.append.md"}

	switch {
	case afterExamples:
		b.WriteString("## Exercise: " + e.name + "\n\n")

		level = 1
	case intro != "":
		b.WriteString(strings.TrimSpace(intro) + "\n\n")
	default:
		parts = append([]string{"introduction.md", "introduction.append.md"}, parts...)
	}

	for _, name := range parts {
		data, err := readFile(filepath.Join(e.dir, ".docs", name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return "", err
		}

		md, err := admonitions(string(data))
		if err != nil {
			return "", fmt.Errorf("%s %s: %w", e.slug, name, err)
		}

		b.WriteString(demote(md, level) + "\n\n")
	}

	hints, err := readFile(filepath.Join(e.dir, ".docs", "hints.md"))
	if err == nil {
		md, err := admonitions(string(hints))
		if err != nil {
			return "", fmt.Errorf("%s hints.md: %w", e.slug, err)
		}

		b.WriteString(strings.Repeat("#", level+2) + " Hints\n\n" + demote(md, level+1) + "\n\n")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	return strings.TrimSpace(b.String()) + "\n", nil
}

var admonitionStart = regexp.MustCompile(`^\s*~~~~exercism/([a-z]+)\s*$`)

// admonitions turns Exercism's callout blocks (~~~~exercism/note ... ~~~~),
// which plain Markdown shows as code, into block quotes headed by the kind.
func admonitions(md string) (string, error) {
	var out, block []string

	kind := ""

	for line := range strings.SplitSeq(md, "\n") {
		switch {
		case kind == "":
			if m := admonitionStart.FindStringSubmatch(line); m != nil {
				kind, block = m[1], nil
				continue
			}

			out = append(out, line)
		case strings.TrimSpace(line) == "~~~~":
			out = append(out, "> **"+strings.ToUpper(kind[:1])+kind[1:]+"**", ">")
			for l := range strings.SplitSeq(dedent(strings.Trim(strings.Join(block, "\n"), "\n")), "\n") {
				out = append(out, strings.TrimRight("> "+l, " "))
			}

			kind = ""
		default:
			block = append(block, line)
		}
	}

	if kind != "" {
		return "", fmt.Errorf("an ~~~~exercism/%s block is not closed", kind)
	}

	return strings.Join(out, "\n"), nil
}

var heading = regexp.MustCompile(`^(#+) `)

// demote drops the document's level-one heading and moves the others down by
// n levels, leaving code blocks alone.
func demote(md string, n int) string {
	var b strings.Builder

	fenced := false

	for line := range strings.SplitSeq(strings.TrimSpace(md), "\n") {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		}

		if !fenced {
			if strings.HasPrefix(line, "# ") {
				continue
			}

			line = heading.ReplaceAllString(line, "$1"+strings.Repeat("#", n)+" ")
		}

		b.WriteString(line + "\n")
	}

	return strings.TrimSpace(b.String())
}

// declareMissing adds to the first stub file the types, constants and
// variables the stubs use but leave for the learner to declare, taken from the
// solution, so that the starting code builds: a struct type comes without its
// fields, anything else as the solution declares it.
func declareMissing(code map[string][]byte, stubs []string, solution map[string][]byte) error {
	if len(stubs) == 0 {
		return nil
	}

	for range 10 {
		names, err := undefinedNames(code)
		if err != nil || len(names) == 0 {
			return err
		}

		decls, err := solutionDecls(solution, names)
		if err != nil || len(decls) == 0 {
			return err // zeroStubs reports what is still undefined
		}

		src, err := insertDecls(code[stubs[0]], decls)
		if err != nil {
			return err
		}

		code[stubs[0]] = src
	}

	return errors.New("the declarations taken from the solution need more and more declarations")
}

// undefinedNames type-checks the non-test files of code and returns the
// names reported as undefined.
func undefinedNames(code map[string][]byte) (map[string]bool, error) {
	fset := token.NewFileSet()

	var files []*ast.File

	for name, src := range code {
		if strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") {
			continue
		}

		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}

		files = append(files, f)
	}

	names := map[string]bool{}
	conf := types.Config{
		Importer: importer.ForCompiler(fset, "source", nil),
		Error: func(err error) {
			if te, ok := errors.AsType[types.Error](err); ok {
				if name, ok := strings.CutPrefix(te.Msg, "undefined: "); ok {
					names[name] = true
				}
			}
		},
	}

	_, _ = conf.Check("lesson", fset, files, nil) // the errors went to conf.Error

	return names, nil
}

// missingDecl is a declaration taken from the solution for names the stub
// leaves undeclared.
type missingDecl struct {
	names    []string
	doc      string // the solution's doc comment
	code     string
	isImport bool
}

// solutionDecls returns the solution's declarations of names, in the
// solution's order: a struct type without its fields, a constant or variable
// with the rest of its declaration, and the imports they use.
func solutionDecls(solution map[string][]byte, names map[string]bool) ([]missingDecl, error) {
	var decls []missingDecl

	for _, name := range slices.Sorted(maps.Keys(solution)) {
		fset := token.NewFileSet()

		f, err := parser.ParseFile(fset, name, solution[name], parser.ParseComments)
		if err != nil {
			return nil, err
		}

		s := solutionFile{src: solution[name], fset: fset}

		for _, is := range f.Imports {
			if name := importName(is); names[name] {
				decls = append(decls, missingDecl{names: []string{name}, code: "import " + s.text(is), isImport: true})
			}
		}

		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok != token.IMPORT {
				decls = append(decls, s.missing(g, names)...)
			}
		}
	}

	return decls, nil
}

// solutionFile is the source of a solution file, for taking declarations
// out of it.
type solutionFile struct {
	src  []byte
	fset *token.FileSet
}

func (s solutionFile) text(n ast.Node) string {
	return string(s.src[s.fset.Position(n.Pos()).Offset:s.fset.Position(n.End()).Offset])
}

func (s solutionFile) doc(c *ast.CommentGroup) string {
	if c == nil {
		return ""
	}

	return s.text(c)
}

// missing returns the declarations of names in g.
func (s solutionFile) missing(g *ast.GenDecl, names map[string]bool) []missingDecl {
	if g.Tok != token.TYPE {
		if wanted := slices.DeleteFunc(declNames(g), func(n string) bool { return !names[n] }); len(wanted) > 0 {
			return []missingDecl{{names: wanted, code: s.text(g)}}
		}

		return nil
	}

	var decls []missingDecl

	for _, spec := range g.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok || !names[ts.Name.Name] {
			continue
		}

		d := missingDecl{names: []string{ts.Name.Name}, doc: s.doc(ts.Doc), code: s.typeCode(ts)}
		if d.doc == "" && len(g.Specs) == 1 {
			d.doc = s.doc(g.Doc)
		}

		decls = append(decls, d)
	}

	return decls
}

// typeCode is the declaration of ts, without the fields of a struct.
func (s solutionFile) typeCode(ts *ast.TypeSpec) string {
	if _, isStruct := ts.Type.(*ast.StructType); !isStruct {
		return "type " + s.text(ts)
	}

	params := ""
	if ts.TypeParams != nil {
		params = string(s.src[s.fset.Position(ts.TypeParams.Opening).Offset : s.fset.Position(ts.TypeParams.Closing).Offset+1])
	}

	return "type " + ts.Name.Name + params + " struct {\n\t// TODO: add the fields\n}"
}

// insertDecls puts each declaration right after a stub comment that names it,
// such as "Define the Number type here.", or else after the stub's imports.
func insertDecls(src []byte, decls []missingDecl) ([]byte, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "stub.go", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	docs := map[*ast.CommentGroup]bool{}

	for _, d := range f.Decls {
		if doc := declDoc(d); doc != nil {
			docs[doc] = true
		}
	}

	end := f.Name.End()

	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			end = g.End()
		}
	}

	type insert struct {
		at   int
		text string
	}

	var inserts []insert

	for _, d := range decls {
		if d.isImport {
			inserts = append(inserts, insert{fset.Position(f.Name.End()).Offset, "\n\n" + d.code + "\n"})
			continue
		}

		ins := insert{fset.Position(end).Offset, "\n\n" + d.doc + "\n" + d.code + "\n"}

		for _, c := range f.Comments {
			if !docs[c] && slices.ContainsFunc(d.names, func(n string) bool { return wordIn(c.Text(), n) }) {
				ins = insert{fset.Position(c.End()).Offset, "\n" + d.code + "\n"}
				break
			}
		}

		inserts = append(inserts, ins)
	}

	// Insert from the end, and declarations that share a place in reverse,
	// so that they keep the solution's order.
	slices.Reverse(inserts)
	slices.SortStableFunc(inserts, func(a, b insert) int { return b.at - a.at })

	out := slices.Clone(src)
	for _, ins := range inserts {
		out = slices.Concat(out[:ins.at], []byte(ins.text), out[ins.at:])
	}

	return format.Source(out)
}

// importName is the name an import declares in the file.
func importName(is *ast.ImportSpec) string {
	if is.Name != nil {
		return is.Name.Name
	}

	p, _ := strconv.Unquote(is.Path.Value)

	return path.Base(p)
}

// wordIn reports whether text has word as a whole word.
func wordIn(text, word string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`).MatchString(text)
}

// errUntyped reports a stub that does not type-check, so its panics cannot
// become zero values.
var errUntyped = errors.New("the stub does not type-check")

// zeroStubs replaces the body of each stub function that only panics, as
// Exercism stubs do, with a return of zero values, so the starting code runs
// and its tests fail one by one. It needs the stubs to type-check.
func zeroStubs(code map[string][]byte, stubs []string) error {
	fset := token.NewFileSet()

	var files []*ast.File

	parsed := map[string]*ast.File{}

	for name, src := range code {
		if strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") {
			continue
		}

		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			return err
		}

		files = append(files, f)
		parsed[name] = f
	}

	info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}

	pkg, err := conf.Check("lesson", fset, files, info)
	if err != nil {
		return fmt.Errorf("%w: %w", errUntyped, err)
	}

	qualifier := types.RelativeTo(pkg)

	for _, name := range stubs {
		f := parsed[name]
		if f == nil {
			continue
		}

		src := code[name]

		var out strings.Builder

		pos := 0

		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !onlyPanics(fn.Body) {
				continue
			}

			sig, ok := info.Defs[fn.Name].Type().(*types.Signature)
			if !ok {
				continue
			}

			from, to := fset.Position(fn.Body.Lbrace).Offset, fset.Position(fn.Body.Rbrace).Offset+1
			out.Write(src[pos:from])
			out.WriteString(zeroBody(sig, qualifier))

			pos = to
		}

		out.Write(src[pos:])
		code[name] = []byte(out.String())
	}

	return nil
}

func onlyPanics(body *ast.BlockStmt) bool {
	if len(body.List) != 1 {
		return false
	}

	expr, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}

	call, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return false
	}

	id, ok := call.Fun.(*ast.Ident)

	return ok && id.Name == "panic"
}

func zeroBody(sig *types.Signature, q types.Qualifier) string {
	res := sig.Results()
	if res.Len() == 0 {
		return "{\n\t// TODO: implement\n}"
	}

	if res.At(0).Name() != "" {
		return "{\n\treturn // TODO: implement\n}"
	}

	zeros := make([]string, res.Len())
	for i := range zeros {
		zeros[i] = zeroValue(res.At(i).Type(), q)
	}

	return "{\n\treturn " + strings.Join(zeros, ", ") + " // TODO: implement\n}"
}

func zeroValue(t types.Type, q types.Qualifier) string {
	if tp, ok := t.(*types.TypeParam); ok {
		return "*new(" + tp.Obj().Name() + ")"
	}

	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return "false"
		case u.Info()&types.IsString != 0:
			return `""`
		case u.Info()&types.IsNumeric != 0:
			return "0"
		}
	case *types.Struct, *types.Array:
		return types.TypeString(t, q) + "{}"
	}

	return "nil"
}
