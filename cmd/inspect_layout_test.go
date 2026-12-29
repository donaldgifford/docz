package cmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v2/pkg/layout"
)

// TestInspect_Layout holds the layout field to pkg/layout's model of the
// document, with the eyebrow docz-api gives it: the repository's name from
// the remote, and the type's label.
func TestInspect_Layout(t *testing.T) {
	tests := []struct{ fixture, id, eyebrow string }{
		{"rfc", "RFC-0001", "r · RFC"},
		{"adr", "ADR-0001", "r · ADR"},
		{"design", "DESIGN-0002", "r · Design"},
		{"impl", "IMPL-0001", "r · Implementation plan"},
		{"investigation", "INV-0001", "r · Investigation"},
		{"custom", "FW-0001", "r · frameworks"},
	}

	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			r, out, _ := fixtureRunner(t, tt.fixture)
			r.Git = staticGit{Remote: "https://github.com/o/r"}

			got := inspectJSON(t, r, out, tt.id)

			l := got.Layout
			if l == nil {
				t.Fatalf("inspect(%q) has no layout", tt.id)
			}

			if l.SchemaVersion != layout.SchemaVersion || l.Header.ID != tt.id || l.Header.Eyebrow != tt.eyebrow {
				t.Errorf("layout schema_version %d, header %+v", l.SchemaVersion, l.Header)
			}

			if len(l.Sections) == 0 || l.Inferred != got.Inferred {
				t.Errorf("layout has %d sections, inferred %v beside inspect's %v", len(l.Sections), l.Inferred, got.Inferred)
			}

			want, err := layout.Build([]byte(got.Content), layout.Options{Type: got.Type, Site: "r"})
			if err != nil {
				t.Fatal(err)
			}

			// A marked document lays out the same with no heading spec.
			if !l.Inferred && len(want.Sections) != len(l.Sections) {
				t.Errorf("layout has %d sections, pkg/layout gives %d for the content", len(l.Sections), len(want.Sections))
			}
		})
	}
}

// TestInspect_LayoutWithoutRemote names the repository by its root when
// git has no remote for it.
func TestInspect_LayoutWithoutRemote(t *testing.T) {
	r, out, root := fixtureRunner(t, "rfc")

	got := inspectJSON(t, r, out, "RFC-0001")
	if want := filepath.Base(root) + " · RFC"; got.Layout == nil || got.Layout.Header.Eyebrow != want {
		t.Errorf("layout = %+v, want the eyebrow %q", got.Layout, want)
	}
}

// TestInspect_NoLayoutWithoutFrontmatter leaves the field out for a
// document pkg/layout refuses, which inspect still reads.
func TestInspect_NoLayoutWithoutFrontmatter(t *testing.T) {
	r, out, root := fixtureRunner(t, "design")

	rel := "docs/design/draft.md"
	vtestWrite(t, filepath.Join(root, rel), "## Overview\n\nText.\n")

	got := inspectJSON(t, r, out, rel)
	if got.Layout != nil || strings.Contains(out.String(), `"layout"`) {
		t.Errorf("a document with no frontmatter has a layout:\n%s", out.String())
	}
}
