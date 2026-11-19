package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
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

// code returns the lesson's code files and the solution files that replace
// the stubs.
func (e *exercise) code() (code, solution map[string][]byte, err error) {
	code, solution = map[string][]byte{}, map[string][]byte{}

	for _, name := range slices.Concat(e.files.Solution, e.files.Test, e.files.Editor) {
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

	// A stub that leaves a type for the learner to declare does not
	// type-check; it keeps its panics, and its lesson declares that the
	// starting code does not build.
	if err := zeroStubs(code, e.files.Solution); err != nil && !errors.Is(err, errUntyped) {
		return nil, nil, fmt.Errorf("%s: %w", e.slug, err)
	}

	return code, solution, nil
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
