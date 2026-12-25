package architecture

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const module = "github.com/DevWolk/go-course"

// code is the module's own packages with everything needed to type-check them.
type code struct {
	fset     *token.FileSet
	packages map[string][]*ast.File // by path in the module, without tests
	tests    map[string][]*ast.File
	exports  map[string]string // import path -> compiled export data
}

// load reads the packages of the command, the course and its tools.
func load(t *testing.T) *code {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "-export",
		"-json=ImportPath,Dir,Export,GoFiles,TestGoFiles,XTestGoFiles", "./cmd/...", "./internal/...", "./tools/...", "net/http/httputil")
	cmd.Dir = filepath.Join("..", "..")
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	c := &code{fset: token.NewFileSet(), packages: map[string][]*ast.File{}, tests: map[string][]*ast.File{}, exports: map[string]string{}}

	for dec := json.NewDecoder(strings.NewReader(string(out))); ; {
		var p struct {
			ImportPath, Dir, Export            string
			GoFiles, TestGoFiles, XTestGoFiles []string
		}

		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return c
		} else if err != nil {
			t.Fatal(err)
		}

		c.exports[p.ImportPath] = p.Export

		if name, own := strings.CutPrefix(p.ImportPath, module+"/"); own {
			c.packages[name] = c.parse(t, p.Dir, p.GoFiles)
			c.tests[name] = c.parse(t, p.Dir, append(p.TestGoFiles, p.XTestGoFiles...))
		}
	}
}

func (c *code) parse(t *testing.T, dir string, names []string) []*ast.File {
	t.Helper()

	var files []*ast.File

	for _, name := range names {
		f, err := parser.ParseFile(c.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}

		files = append(files, f)
	}

	return files
}

// info type-checks the files as the package named name in the module.
func (c *code) info(t *testing.T, name string, files []*ast.File) *types.Info {
	t.Helper()

	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(c.fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(c.exports[path])
	})}

	if _, err := conf.Check(module+"/"+name, c.fset, files, info); err != nil {
		t.Fatal(err)
	}

	return info
}
