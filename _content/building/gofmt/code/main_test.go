package main

import (
	"errors"
	"go/scanner"
	"slices"
	"strings"
	"testing"
)

const tidy = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n"

func TestFormat(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "already formatted", src: tidy, want: tidy},
		{
			name: "spaces and braces",
			src:  "package main\nimport \"fmt\"\nfunc main(){\n    fmt.Println( \"hi\" )\n}",
			want: tidy,
		},
		{
			name: "import order",
			src:  "package main\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n",
			want: "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n",
		},
		{
			name: "alignment",
			src:  "package main\n\nvar (\n\tx = 1 // one\n\tlonger = 2 // two\n)\n",
			want: "package main\n\nvar (\n\tx      = 1 // one\n\tlonger = 2 // two\n)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Format("main.go", tt.src)
			if err != nil {
				t.Fatalf("Format(%q, %q) returned the error %q", "main.go", tt.src, err)
			}

			if got != tt.want {
				t.Errorf("Format(%q, %q)\n got: %q\nwant: %q\nUse format.Source.", "main.go", tt.src, got, tt.want)
			}
		})
	}
}

func TestFormatSyntaxError(t *testing.T) {
	src := "package main\n\nfunc main() {\n"

	got, err := Format("broken.go", src)
	if err == nil {
		t.Fatalf("Format(%q, %q) = %q, nil; want an error, since the file does not parse", "broken.go", src, got)
	}

	if !strings.HasPrefix(err.Error(), "broken.go") {
		t.Errorf("Format(%q, ...) returned the error %q; it should start with the file name", "broken.go", err)
	}

	// go/format reports syntax errors as a scanner.ErrorList.
	if _, ok := errors.AsType[scanner.ErrorList](err); !ok {
		t.Errorf("Format(%q, ...) returned the error %q, which does not wrap the error from format.Source; build it with fmt.Errorf and %%w", "broken.go", err)
	}
}

func TestUnformatted(t *testing.T) {
	const messy = "package main\nfunc main(){}\n"

	broken := "package main\n\nfunc main() {\n"

	tests := []struct {
		name      string
		files     map[string]string
		want      []string
		wantErrIn []string // file names the error must mention
	}{
		{name: "no files", files: map[string]string{}, want: nil},
		{name: "all formatted", files: map[string]string{"a.go": tidy, "b.go": tidy}, want: nil},
		{
			name:  "some unformatted",
			files: map[string]string{"d.go": messy, "a.go": tidy, "c.go": messy, "b.go": tidy},
			want:  []string{"c.go", "d.go"},
		},
		{
			name:      "syntax errors",
			files:     map[string]string{"x.go": broken, "a.go": messy, "y.go": broken, "b.go": tidy},
			want:      []string{"a.go"},
			wantErrIn: []string{"x.go", "y.go"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Unformatted(tt.files)

			if !slices.Equal(got, tt.want) {
				t.Errorf("Unformatted(...) returned the names %q; want %q, sorted, without the files that do not parse", got, tt.want)
			}

			switch {
			case len(tt.wantErrIn) == 0 && err != nil:
				t.Errorf("Unformatted(...) returned the error %q; want nil", err)
			case len(tt.wantErrIn) > 0 && err == nil:
				t.Errorf("Unformatted(...) returned a nil error; want one that names %q. Keep checking after a file fails and join the errors.", tt.wantErrIn)
			case err != nil:
				for _, name := range tt.wantErrIn {
					if !strings.Contains(err.Error(), name) {
						t.Errorf("Unformatted(...) returned the error %q; it should name %s. Keep checking after a file fails and join the errors with errors.Join.", err, name)
					}
				}
			}
		})
	}
}
