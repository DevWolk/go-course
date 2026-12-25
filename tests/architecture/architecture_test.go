// Package architecture checks the rules of docs/architecture.md.
package architecture

import (
	"go/ast"
	"go/parser"
	"go/types"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	containers = "internal/containers/"
	ship       = "internal/ship/"
	app        = "internal/app"

	// content holds the types that every interface shows.
	content = "content"

	// actions is the type that holds the actions of a container.
	actions = "Actions"
)

// edges are the only imports from one container to another. A new edge is a
// design decision: add it here and to the picture in docs/architecture.md.
var edges = map[string][]string{
	"workspace": {content},
	"practice":  {content, "progress", "workspace"},
	"lessons":   {content, "progress", "workspace"},
}

// helpers are the ship packages that belong to one interface.
var helpers = map[string]string{"http": ship + "httpx", "cli": ship + "clix"}

func TestArchitecture(t *testing.T) {
	t.Parallel()

	c := load(t)
	if len(c.packages) < 20 {
		t.Fatalf("checked %d packages; most of the code is missing", len(c.packages))
	}

	used := map[string]map[string]bool{}

	for name, files := range c.packages {
		for _, v := range c.check(t, name, files) {
			t.Error(v)
		}

		for _, f := range c.tests[name] {
			if slices.ContainsFunc(imports(f), func(to string) bool { return within(rel(to), app) }) && !within(name, app) {
				t.Errorf("%s: its tests import the app; put them into tests/contracts", name)
			}
		}

		from := container(name)
		if used[from] == nil {
			used[from] = map[string]bool{}
		}

		for _, f := range files {
			for _, to := range imports(f) {
				if to := container(rel(to)); to != "" && to != from {
					used[from][to] = true
				}
			}
		}
	}

	for from, to := range edges {
		if got := slices.Sorted(maps.Keys(used[from])); !slices.Equal(got, to) {
			t.Errorf("container %s imports %v, but edges declares %v", from, got, to)
		}
	}
}

// check returns what the files of a package break.
func (c *code) check(t *testing.T, name string, files []*ast.File) []string {
	t.Helper()

	var broken []string

	report := func(n ast.Node, why string) {
		broken = append(broken, c.fset.Position(n.Pos()).String()+": "+why)
	}

	if within(name, "internal") && !within(name, app) && container(name) == "" && !strings.HasPrefix(name, ship) {
		report(files[0], "internal holds only app, containers and ship")
	}

	for _, f := range files {
		for _, spec := range f.Imports {
			to, _ := strconv.Unquote(spec.Path.Value)
			if why := forbidden(name, to); why != "" {
				report(spec, "imports "+to+": "+why)
			}
		}
	}

	if len(broken) > 0 {
		return broken
	}

	info := c.info(t, name, files)

	for _, f := range files {
		for _, decl := range f.Decls {
			if container(name) != "" && !adapter(name) {
				actionRules(decl, name, info, report)
			}

			ast.Inspect(decl, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if why := forbiddenUse(name, info.Uses[id]); why != "" {
						report(id, "uses "+id.Name+": "+why)
					}
				}

				return true
			})
		}
	}

	return broken
}

// forbidden says why the package from may not import to, or "".
func forbidden(from, to string) string {
	target := rel(to)
	own := target != to || to == module

	switch {
	case within(from, app):
		return ""
	case within(from, "cmd"):
		if own && !within(target, app) {
			return "the command only starts the app"
		}

		return ""
	case within(target, app):
		return "only the command starts the app"
	case strings.HasPrefix(from, "tools/"):
		if adapter(target) {
			return "tools use the cores"
		}

		return ""
	case adapter(from):
		return forbiddenInAdapter(from, target)
	case !own && strings.Contains(strings.Split(to, "/")[0], "."):
		return "only an adapter or the app uses a library"
	case container(from) != "":
		return forbiddenInCore(from, target)
	default:
		return forbiddenInShip(target)
	}
}

func forbiddenInShip(target string) string {
	if container(target) != "" || target == ship+"web" {
		return "ship knows neither the containers nor the shell"
	}

	return ""
}

func forbiddenInAdapter(from, target string) string {
	switch {
	case target == ship+"web":
		return "the shell gets its features from the app"
	case adapter(target):
		return "an adapter does not use another adapter"
	case container(target) != "" && container(target) != container(from) && container(target) != content:
		return "an adapter uses its own container, and the types of content"
	}

	for name, helper := range helpers {
		if target == helper && path.Base(from) != name {
			return "a helper of another interface"
		}
	}

	return ""
}

func forbiddenInCore(from, target string) string {
	helper := slices.Contains(slices.Collect(maps.Values(helpers)), target)

	switch {
	case within(target, "net/http") || target == "flag" || target == ship+"web" || helper:
		return "a core knows no interface"
	case adapter(target):
		return "a core does not know its adapters"
	case container(target) != "" && container(target) != container(from) && !slices.Contains(edges[container(from)], container(target)):
		return "not a declared edge between containers"
	}

	return ""
}

// forbiddenUse says why the package from may not use an object, or "".
func forbiddenUse(from string, object types.Object) string {
	if object == nil || object.Pkg() == nil || container(from) == "" {
		return ""
	}

	target := rel(object.Pkg().Path())

	if fn, ok := object.(*types.Func); ok {
		if adapter(from) {
			return forbiddenCall(from, target, fn)
		}

		if to := container(target); to != "" && to != container(from) && (fn.Name() == "Open" || fn.Name() == "New") {
			return "only the app builds stores and actions"
		}
	}

	name := target + "." + object.Name()
	if !adapter(from) && (strings.HasPrefix(name, "fmt.Print") || name == "os.Stdout" || name == "os.Stderr") {
		return "a core returns data and prints nothing"
	}

	return ""
}

// forbiddenCall says why an adapter may not use a function or method, or "".
func forbiddenCall(from, target string, fn *types.Func) string {
	switch {
	case target == from:
	case container(target) != "":
		if fn.Name() != "Run" || !isAction(receiver(fn)) {
			return "an adapter calls actions only"
		}
	case strings.HasPrefix(target, ship) && target != helpers[path.Base(from)]:
		return "an adapter leaves the work to an action"
	}

	return ""
}

// actionRules checks a declaration of a core: an action has one exported
// method, Run, and hidden dependencies; Actions holds actions only; and
// nothing else in the core uses them, because what actions share is a task.
func actionRules(decl ast.Decl, name string, info *types.Info, report func(ast.Node, string)) {
	if fn, ok := decl.(*ast.FuncDecl); ok {
		recv := ""
		if fn.Recv != nil {
			recv = typeName(fn.Recv.List[0].Type)
		}

		if isAction(recv) && fn.Name.IsExported() && fn.Name.Name != "Run" {
			report(fn, recv+"."+fn.Name.Name+": an action has one exported method, Run")
		}

		if recv != actions && !returnsActions(fn) {
			noActions(fn, recv, name, info, report)
		}

		return
	}

	gen, ok := decl.(*ast.GenDecl)
	if !ok {
		return
	}

	for _, spec := range gen.Specs {
		typ, ok := spec.(*ast.TypeSpec)
		if !ok {
			noActions(spec, "", name, info, report)
			continue
		}

		if typ.Name.Name != actions {
			noActions(typ, typ.Name.Name, name, info, report)
		}

		if fields, ok := typ.Type.(*ast.StructType); ok {
			fieldRules(typ.Name.Name, fields.Fields.List, report)
		}
	}
}

func fieldRules(typ string, fields []*ast.Field, report func(ast.Node, string)) {
	for _, field := range fields {
		switch {
		case typ == actions && !isAction(typeName(field.Type)):
			report(field, "Actions holds actions only")
		case isAction(typ) && (len(field.Names) == 0 || field.Names[0].IsExported()):
			report(field, typ+": the dependencies of an action are not exported")
		}
	}
}

// noActions reports the action types of the package that a node uses, apart
// from the one it belongs to.
func noActions(node ast.Node, own, name string, info *types.Info, report func(ast.Node, string)) {
	ast.Inspect(node, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || id.Name == own || !isAction(id.Name) && id.Name != actions {
			return true
		}

		if typ, ok := info.Uses[id].(*types.TypeName); ok && typ.Pkg() != nil && rel(typ.Pkg().Path()) == name {
			report(id, "uses "+id.Name+": actions share a task, not each other")
		}

		return true
	})
}

func isAction(name string) bool { return strings.HasSuffix(name, "Action") }

func returnsActions(fn *ast.FuncDecl) bool {
	return fn.Type.Results != nil && slices.ContainsFunc(fn.Type.Results.List, func(f *ast.Field) bool { return typeName(f.Type) == actions })
}

func typeName(typ ast.Expr) string {
	if star, ok := typ.(*ast.StarExpr); ok {
		typ = star.X
	}

	if id, ok := typ.(*ast.Ident); ok {
		return id.Name
	}

	return ""
}

// receiver returns the name of the type that fn is a method of, or "".
func receiver(fn *types.Func) string {
	recv := fn.Signature().Recv()
	if recv == nil {
		return ""
	}

	typ := recv.Type()
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}

	if named, ok := typ.(*types.Named); ok {
		return named.Obj().Name()
	}

	return ""
}

func imports(f *ast.File) []string {
	var paths []string

	for _, spec := range f.Imports {
		to, _ := strconv.Unquote(spec.Path.Value)
		paths = append(paths, to)
	}

	return paths
}

// rel returns a package of this module relative to it, and others unchanged.
func rel(pkg string) string { return strings.TrimPrefix(pkg, module+"/") }

func within(pkg, dir string) bool { return pkg == dir || strings.HasPrefix(pkg, dir+"/") }

// container returns the name of the container that holds pkg, or "".
func container(pkg string) string {
	rest, ok := strings.CutPrefix(pkg, containers)
	if !ok {
		return ""
	}

	name, _, _ := strings.Cut(rest, "/")

	return name
}

func adapter(pkg string) bool { return container(pkg) != "" && strings.Contains(pkg, "/ui/") }

// TestRulesFindWhatBreaksThem adds a file to a package and wants the rules to
// find what is wrong with it.
func TestRulesFindWhatBreaksThem(t *testing.T) {
	t.Parallel()

	const (
		core  = containers + "practice"
		http  = containers + "workspace/ui/http"
		tools = containers + "practice/ui/mcp"
		mod   = module + "/"
		cont  = mod + containers
	)

	c := load(t)

	for _, tt := range []struct {
		name, pkg, src string
		want           string // part of the first violation; "" for none
	}{
		// What the package may do.
		{"core uses a declared edge", core, `import "` + cont + `workspace"; var _ workspace.File`, ""},
		{"core uses ship", core, `import "` + mod + ship + `runner"; var _ runner.Result`, ""},
		{"adapter uses a library", http, `import "github.com/yuin/goldmark"; var _ = goldmark.New()`, ""},
		{"adapter converts to a type of content", http, `import "` + cont + `content"; var _ = content.Kind("text")`, ""},
		{"adapter runs an action", http, `func (h Handler) x() { h.Actions.Path.Run("") }`, ""},
		{"adapter shows a type of ship", tools, `import "` + mod + ship + `runner"; var _ runner.Result`, ""},
		{"action uses a task", core, `import "` + cont + `content"; type xAction struct{ b bench }; func (a xAction) Run(l *content.Lesson) { changed(a.b.files, l) }`, ""},
		{"command uses the app", "cmd/gocourse", `import "` + mod + app + `"; var _ app.App`, ""},
		{"tool uses a core", "tools/lessonfix", `import "` + cont + `workspace"; var _ = workspace.GoMod()`, ""},

		// Imports.
		{"core uses an undeclared edge", core, `import _ "` + cont + `lessons"`, "declared edge"},
		{"core uses its adapter", core, `import _ "` + cont + `practice/ui/http"`, "adapters"},
		{"core uses HTTP", core, `import _ "net/http"`, "no interface"},
		{"core uses a part of HTTP", core, `import _ "net/http/httputil"`, "no interface"},
		{"core uses an adapter helper", core, `import _ "` + mod + ship + `httpx"`, "no interface"},
		{"core uses a library", core, `import _ "github.com/yuin/goldmark"`, "uses a library"},
		{"core uses the app", core, `import _ "` + mod + app + `"`, "starts the app"},
		{"adapter uses another container", http, `import _ "` + cont + `practice"`, "own container"},
		{"adapter uses another adapter", http, `import _ "` + cont + `workspace/ui/cli"`, "another adapter"},
		{"adapter uses the helper of another interface", http, `import _ "` + mod + ship + `clix"`, "another interface"},
		{"adapter uses the shell", http, `import _ "` + mod + ship + `web"`, "shell"},
		{"ship uses a container", ship + "runner", `import _ "` + cont + `content"`, "neither"},
		{"ship uses the shell", ship + "runner", `import _ "` + mod + ship + `web"`, "neither"},
		{"ship uses the app", ship + "web", `import _ "` + mod + app + `"`, "starts the app"},
		{"ship uses a library", ship + "hostfile", `import _ "github.com/yuin/goldmark"`, "uses a library"},
		{"command uses a container", "cmd/gocourse", `import _ "` + cont + `content"`, "only starts"},
		{"command uses the root package", "cmd/gocourse", `import _ "` + module + `"`, "only starts"},
		{"tool uses an adapter", "tools/lessonfix", `import _ "` + cont + `lessons/ui/cli"`, "cores"},
		{"package beside the three directories", "internal/util", ``, "only app, containers and ship"},
		{"code in internal itself", "internal", ``, "only app, containers and ship"},

		// What a package does with its imports.
		{"adapter calls a store", http, `import "` + cont + `workspace"; type y struct{ s *workspace.Store }; func (h y) x() { h.s.Reset(nil) }`, "actions only"},
		{"adapter holds a function of a core", http, `import "` + cont + `workspace"; var _ = workspace.Open`, "actions only"},
		{"adapter hides the package name", http, `import . "` + cont + `workspace"; var _ = GoMod()`, "actions only"},
		{"adapter runs code itself", tools, `import "` + mod + ship + `runner"; var _, _ = runner.Runner{}.Run(nil, "")`, "leaves the work"},
		{"core opens a store", containers + "lessons", `import "` + cont + `workspace"; var _, _ = workspace.Open("")`, "only the app builds"},
		{"core prints", core, `import "fmt"; func x() { fmt.Println() }`, "prints nothing"},
		{"core writes to the terminal", core, `import "os"; var x = os.Stdout`, "prints nothing"},

		// Actions.
		{"action with a second method", core, `type xAction struct{}; func (xAction) Run() {}; func (xAction) Preview() {}`, "one exported method"},
		{"action shows a dependency", core, `type xAction struct{ B bench }`, "not exported"},
		{"action is made of an action", core, `type xAction struct{ CheckAction }`, "uses CheckAction"},
		{"action holds an action", core, `type xAction struct{ check CheckAction }`, "uses CheckAction"},
		{"action holds all actions", core, `type xAction struct{ all Actions }`, "uses Actions"},
		{"action calls an action", core, `type xAction struct{ b bench }; func (a xAction) Run() { RunAction{a.b}.Run(nil, "") }`, "uses RunAction"},
		{"task calls an action", core, `func (b bench) x() { RunAction{b}.Run(nil, "") }`, "uses RunAction"},
		{"variable holds an action", core, `var x RunAction`, "uses RunAction"},
		{"Actions holds something else", containers + "progress", `type Actions struct{ Peek *Store }`, "holds actions only"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f, err := parser.ParseFile(c.fset, "added.go", "package "+packageName(c, tt.pkg)+"\n"+tt.src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}

			got := c.check(t, tt.pkg, append(slices.Clone(c.packages[tt.pkg]), f))

			switch {
			case tt.want == "" && len(got) > 0:
				t.Fatalf("allowed, but got %q", got)
			case tt.want != "" && (len(got) == 0 || !strings.Contains(got[0], tt.want)):
				t.Fatalf("got %q, want a violation with %q", got, tt.want)
			}
		})
	}
}

func packageName(c *code, pkg string) string {
	if files := c.packages[pkg]; len(files) > 0 {
		return files[0].Name.Name
	}

	return "x"
}
