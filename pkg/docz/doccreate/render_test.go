package doccreate_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/doccreate"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docfile"
)

// TestRenderEqualsWhatCreateWrites is the proof that the split changed
// nothing: the bytes a consumer renders and the bytes docz writes are the same
// bytes, or the two paths have drifted.
func TestRenderEqualsWhatCreateWrites(t *testing.T) {
	t.Parallel()

	for _, name := range config.DocTypeNames() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			typ := config.DefaultConfig().Types[name]

			opts := &doccreate.CreateOptions{
				Type:      config.DocType(name),
				Title:     "A placeholder title",
				Author:    "Test Author",
				Status:    typ.Statuses[0],
				Prefix:    typ.IDPrefix,
				IDWidth:   4,
				DocsDir:   dir,
				TypeDir:   typ.Dir,
				CreatedAt: time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC),
			}

			result, err := doccreate.Create(opts)
			if err != nil {
				t.Fatalf("Create: %v", err)
			}

			written, err := os.ReadFile(result.FilePath)
			if err != nil {
				t.Fatal(err)
			}

			rendered, err := doccreate.Render(opts, result.Number)
			if err != nil {
				t.Fatalf("Render: %v", err)
			}

			if rendered.Filename != result.Filename {
				t.Errorf("Render filename = %q, Create wrote %q",
					rendered.Filename, result.Filename)
			}

			if !bytes.Equal(rendered.Content, written) {
				t.Errorf("Render and Create disagree; first difference:\n%s",
					firstDiff(string(rendered.Content), string(written)))
			}
		})
	}
}

// TestRender_CRLFTemplateOverrideRendersLF pins DESIGN-0030 part 1 for
// Create: a template override checked out with CRLF renders the document its
// LF twin does, so nothing docz creates starts life with a carriage return.
func TestRender_CRLFTemplateOverrideRendersLF(t *testing.T) {
	t.Parallel()

	const tmpl = "---\nid: {{ .Prefix }}-{{ .Number }}\ntitle: \"{{ .Title }}\"\n" +
		"status: {{ .Status }}\nauthor: {{ .Author }}\ncreated: {{ .Date }}\n---\n\n" +
		"# {{ .Prefix }}-{{ .Number }}: {{ .Title }}\n\n## Summary\n"

	render := func(t *testing.T, body string) []byte {
		t.Helper()

		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, config.TemplatesDir), 0o755); err != nil {
			t.Fatal(err)
		}

		path := filepath.Join(dir, config.TemplatesDir, "rfc.md")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}

		rendered, err := doccreate.Render(&doccreate.CreateOptions{
			Type:      "rfc",
			Title:     "A placeholder title",
			Author:    "Test Author",
			Status:    "Draft",
			Prefix:    "RFC",
			DocsDir:   dir,
			CreatedAt: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
		}, "0001")
		if err != nil {
			t.Fatalf("Render: %v", err)
		}

		return rendered.Content
	}

	want := render(t, tmpl)
	got := render(t, strings.ReplaceAll(tmpl, "\n", "\r\n"))

	if !bytes.Equal(got, want) {
		t.Errorf("Render(CRLF template) = %q, want the LF template's %q", got, want)
	}

	if bytes.IndexByte(got, '\r') >= 0 {
		t.Errorf("Render(CRLF template) holds a carriage return: %q", got)
	}
}

// TestNextNumber counts from what a directory already holds.
func TestNextNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files []string
		width int
		want  string
	}{
		{name: "an empty directory starts at one", width: 4, want: "0001"},
		{
			name:  "one past the highest, not one past the count",
			files: []string{"0001-a.md", "0007-b.md"},
			width: 4,
			want:  "0008",
		},
		{
			name:  "a gap is not filled",
			files: []string{"0001-a.md", "0003-c.md"},
			width: 4,
			want:  "0004",
		},
		{
			name:  "files that are not documents are ignored",
			files: []string{"README.md", "notes.txt", "0002-b.md"},
			width: 4,
			want:  "0003",
		},
		{
			name:  "the width is the configured one",
			files: []string{"0001-a.md"},
			width: 2,
			want:  "02",
		},
		{
			// A number wider than the pad is not truncated: an ID is an
			// address, and cutting it would collide with another document.
			name:  "a number wider than the pad keeps its digits",
			files: []string{"12345-a.md"},
			width: 4,
			want:  "12346",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()

			for _, name := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name),
					[]byte("---\n---\n"), docfile.FileMode); err != nil {
					t.Fatal(err)
				}
			}

			got, err := doccreate.NextNumber(dir, tt.width)
			if err != nil {
				t.Fatalf("NextNumber: %v", err)
			}

			if got != tt.want {
				t.Errorf("NextNumber = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestNextNumber_MissingDirectory starts at one rather than failing: a repo's
// first document of a type is created before the type's directory exists.
func TestNextNumber_MissingDirectory(t *testing.T) {
	t.Parallel()

	got, err := doccreate.NextNumber(filepath.Join(t.TempDir(), "nope"), 4)
	if err != nil {
		t.Fatalf("NextNumber: %v", err)
	}

	if got != "0001" {
		t.Errorf("NextNumber = %q, want 0001", got)
	}
}

// firstDiff names the first line two documents differ on, which is enough to
// see what moved without printing a whole rendered template.
func firstDiff(got, want string) string {
	g := strings.Split(got, "\n")
	w := strings.Split(want, "\n")

	for i := range max(len(g), len(w)) {
		var gl, wl string

		if i < len(g) {
			gl = g[i]
		}

		if i < len(w) {
			wl = w[i]
		}

		if gl != wl {
			return fmt.Sprintf("line %d:\n  got  %q\n  want %q", i+1, gl, wl)
		}
	}

	return "(they differ only in length)"
}
