package main

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
)

// The tests in this file hold docz's own schema files, under schema/ at the
// repository root, to the code they describe. The generator itself names no
// docz package; its tests may, as the general tree's do.

// doczSchema loads the repository's schema files.
func doczSchema(t *testing.T) Schema {
	t.Helper()

	schema, err := Load(filepath.Join("..", "..", "schema"))
	if err != nil {
		t.Fatal(err)
	}

	return schema
}

func TestDoczSchema_Types(t *testing.T) {
	t.Parallel()

	schema := doczSchema(t)

	names := make([]string, 0, len(schema.Types))
	for i := range schema.Types {
		names = append(names, schema.Types[i].Name)
	}

	slices.Sort(names)

	want := []string{"adr", "design", "impl", "investigation", "rfc", "runbook"}
	if !slices.Equal(names, want) {
		t.Errorf("types = %v, want %v", names, want)
	}
}

// TestDoczSchema_FrontmatterIsTheStructs holds the schema's frontmatter keys
// to document.Frontmatter's yaml tags, in the struct's order.
func TestDoczSchema_FrontmatterIsTheStructs(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeFor[document.Frontmatter]()
	want := make([]string, 0, typ.NumField())

	for i := range typ.NumField() {
		tag, _, _ := strings.Cut(typ.Field(i).Tag.Get("yaml"), ",")
		want = append(want, tag)
	}

	fields := doczSchema(t).Core.Frontmatter
	got := make([]string, 0, len(fields))

	for _, field := range fields {
		got = append(got, field.Name)
	}

	if !slices.Equal(got, want) {
		t.Errorf("frontmatter keys = %v, want %v", got, want)
	}
}

// TestDoczSchema_MarkersAreTheWalkers holds the marker prefix and the ToC's
// marker to what docparse reads as canonical.
func TestDoczSchema_MarkersAreTheWalkers(t *testing.T) {
	t.Parallel()

	core := doczSchema(t).Core

	doc := "<!--" + core.MarkerPrefix + ":summary:start-->\n<!--" + core.MarkerPrefix + ":summary:end-->\n" +
		"<!--" + core.TocMarker + ":start-->\n<!--" + core.TocMarker + ":end-->\n"

	markers := docparse.Markers([]byte(doc))
	if len(markers) != 4 {
		t.Fatalf("docparse read %d markers from %q, want 4", len(markers), doc)
	}

	for _, m := range markers {
		if !m.Canonical {
			t.Errorf("line %d is not a canonical marker", m.Line)
		}
	}

	if markers[0].Kind != "summary" || markers[2].Kind != docparse.TocKind {
		t.Errorf("kinds = %q and %q", markers[0].Kind, markers[2].Kind)
	}

	if core.TocMarker != docparse.TocKind {
		t.Errorf("toc_marker = %q, want %q", core.TocMarker, docparse.TocKind)
	}
}
