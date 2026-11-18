package main

import (
	"slices"
	"testing"
)

func TestImports(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "single import",
			src:  "package p\n\nimport \"fmt\"\n",
			want: []string{"fmt"},
		},
		{
			name: "group with names, blank and dot imports",
			src: `package p

import (
	"context"
	wire "net/http"
	_ "embed"
	. "strings"

	"example.com/watchctl/internal/ship/fit"
)
`,
			want: []string{"context", "net/http", "embed", "strings", "example.com/watchctl/internal/ship/fit"},
		},
		{
			name: "several import declarations and a raw string",
			src:  "package p\n\nimport \"os\"\nimport `io/fs`\n",
			want: []string{"os", "io/fs"},
		},
		{
			name: "no imports",
			src:  "package p\n\nfunc F() {}\n",
			want: []string{},
		},
		{
			name: "code after the imports is not parsed",
			src:  "package p\n\nimport \"fmt\"\n\nthis is not Go\n",
			want: []string{"fmt"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Imports(tt.src)
			if err != nil {
				t.Fatalf("Imports: %v; want no error", err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("Imports = %q; want %q, unquoted and in source order", got, tt.want)
			}
		})
	}
}

func TestImportsSyntaxError(t *testing.T) {
	for _, src := range []string{
		"",
		"import \"fmt\"\n",
		"package p\n\nimport fmt\n",
	} {
		if got, err := Imports(src); err == nil {
			t.Errorf("Imports(%q) = %q, nil; want the parser's error", src, got)
		}
	}
}

func TestViolation(t *testing.T) {
	const (
		app      = module + "/internal/app"
		apps     = module + "/internal/containers/apps"
		connect  = module + "/internal/containers/connect"
		health   = module + "/internal/containers/health"
		workouts = module + "/internal/containers/workouts"
		fit      = module + "/internal/ship/fit"
		usb      = module + "/internal/ship/usb"
	)

	tests := []struct {
		name, from, to string
		forbidden      bool
	}{
		{name: "entry point builds app", from: module + "/cmd/watchctl", to: app},
		{name: "app wires a feature", from: app, to: connect},
		{name: "app's CLI uses app", from: app + "/cli", to: app},
		{name: "feature cannot import app", from: connect, to: app, forbidden: true},
		{name: "feature UI cannot import app's CLI", from: connect + "/ui/http", to: app + "/cli", forbidden: true},
		{name: "infrastructure cannot import app", from: fit, to: app, forbidden: true},
		{name: "a package named like app is not app", from: connect, to: module + "/internal/application"},

		{name: "infrastructure uses infrastructure", from: usb, to: fit},
		{name: "infrastructure cannot import a feature", from: fit, to: apps, forbidden: true},
		{name: "infrastructure cannot import a feature UI", from: fit, to: apps + "/ui/http", forbidden: true},

		{name: "UI uses its own feature", from: apps + "/ui/http", to: apps},
		{name: "UI uses its own feature's subpackage", from: apps + "/ui/http", to: apps + "/registry"},
		{name: "UI uses infrastructure", from: apps + "/ui/http", to: fit},
		{name: "UI cannot import another feature", from: apps + "/ui/http", to: connect, forbidden: true},
		{name: "UI cannot use another feature through a declared edge", from: connect + "/ui/mcp", to: apps, forbidden: true},
		{name: "UI may use a third-party package", from: apps + "/ui/mcp", to: "github.com/modelcontextprotocol/go-sdk/mcp"},

		{name: "core uses infrastructure", from: apps, to: fit},
		{name: "core uses its own subpackage", from: apps, to: apps + "/registry"},
		{name: "core cannot import its own UI", from: apps, to: apps + "/ui/http", forbidden: true},
		{name: "core cannot import another feature's UI", from: connect, to: apps + "/ui/http", forbidden: true},
		{name: "declared edge", from: workouts, to: connect},
		{name: "declared edge from a subpackage", from: connect + "/queue", to: apps},
		{name: "undeclared edge", from: apps, to: health, forbidden: true},
		{name: "edges are one-way", from: apps, to: connect, forbidden: true},
		{name: "edges do not chain", from: workouts, to: apps, forbidden: true},

		{name: "standard library", from: apps, to: "net/http"},
		{name: "standard library with a dotless path", from: fit, to: "encoding/binary"},
		{name: "reviewed library", from: usb, to: "github.com/google/gousb"},
		{name: "reviewed library is for one package", from: fit, to: "github.com/google/gousb", forbidden: true},
		{name: "unreviewed library in a feature", from: connect, to: "github.com/cenkalti/backoff/v4", forbidden: true},
		{name: "unreviewed library in infrastructure", from: fit, to: "golang.org/x/exp/slices", forbidden: true},
		{name: "own module is not third party", from: fit, to: module + "/internal/ship/paths"},
		{name: "entry point may use any library", from: module + "/cmd/watchctl", to: "github.com/cenkalti/backoff/v4"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := Violation(tt.from, tt.to)

			if tt.forbidden && reason == "" {
				t.Errorf("Violation(%q, %q) = \"\"; want a reason: this import breaks a rule", tt.from, tt.to)
			}

			if !tt.forbidden && reason != "" {
				t.Errorf("Violation(%q, %q) = %q; want \"\": this import is allowed", tt.from, tt.to, reason)
			}
		})
	}
}
