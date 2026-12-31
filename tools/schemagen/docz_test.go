package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"

	apischema "github.com/donaldgifford/docz/v3/api/schema"
	"github.com/donaldgifford/docz/v3/pkg/adr"
	"github.com/donaldgifford/docz/v3/pkg/design"
	"github.com/donaldgifford/docz/v3/pkg/docz/config"
	"github.com/donaldgifford/docz/v3/pkg/docz/doctemplate"
	"github.com/donaldgifford/docz/v3/pkg/docz/document"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/docparse"
	"github.com/donaldgifford/docz/v3/pkg/doczcore/kinds"
	"github.com/donaldgifford/docz/v3/pkg/impl"
	"github.com/donaldgifford/docz/v3/pkg/investigation"
	"github.com/donaldgifford/docz/v3/pkg/rfc"
	"github.com/donaldgifford/docz/v3/pkg/runbook"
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

// headingTables is each type package's hand-written inference table.
var headingTables = map[string]func() kinds.HeadingSpec{
	"rfc":           rfc.Headings,
	"adr":           adr.Headings,
	"design":        design.Headings,
	"impl":          impl.Headings,
	"investigation": investigation.Headings,
	"runbook":       runbook.Headings,
}

// TestDoczSchema_RegionsAreTheHeadingTables holds each type's regions to
// its package's headings table, entry for entry and in the table's order.
// A heading's text is folded as inference folds it; nothing else differs.
func TestDoczSchema_RegionsAreTheHeadingTables(t *testing.T) {
	t.Parallel()

	schema := doczSchema(t)

	if len(schema.Types) != len(headingTables) {
		t.Fatalf("the schema has %d types and %d have a headings table", len(schema.Types), len(headingTables))
	}

	for i := range schema.Types {
		typ := &schema.Types[i]

		t.Run(typ.Name, func(t *testing.T) {
			t.Parallel()

			table, ok := headingTables[typ.Name]
			if !ok {
				t.Fatalf("no headings table for %s", typ.Name)
			}

			want := table()
			flat := typ.Flatten()

			if len(flat) != len(want) {
				t.Fatalf("the schema has %d regions and the table %d entries", len(flat), len(want))
			}

			for j := range flat {
				got := kinds.HeadingRule{
					Kind:   flat[j].Kind,
					Level:  flat[j].Heading.Level,
					Text:   strings.ToLower(flat[j].Heading.Text),
					Prefix: strings.ToLower(flat[j].Heading.Prefix),
					Parent: flat[j].Parent,
				}

				if got != want[j] {
					t.Errorf("entry %d: schema %+v, table %+v", j, got, want[j])
				}
			}
		})
	}
}

// TestDoczSchema_SkeletonsAreTheEmbeddedOnes holds the marker skeleton each
// type's schema implies to templates/schema/<type>.md, line for line.
func TestDoczSchema_SkeletonsAreTheEmbeddedOnes(t *testing.T) {
	t.Parallel()

	schema := doczSchema(t)

	for i := range schema.Types {
		typ := &schema.Types[i]

		t.Run(typ.Name, func(t *testing.T) {
			t.Parallel()

			embedded, err := doctemplate.EmbeddedSchema(typ.Name)
			if err != nil {
				t.Fatal(err)
			}

			want := strings.Split(strings.TrimRight(string(embedded), "\n"), "\n")
			got := strings.Split(strings.TrimRight(Skeleton(schema.Core, typ), "\n"), "\n")

			if len(got) != len(want) {
				t.Errorf("the schema implies %d lines and the skeleton has %d", len(got), len(want))
			}

			for j := 0; j < len(got) && j < len(want); j++ {
				if got[j] != want[j] {
					t.Errorf("line %d: schema %q, skeleton %q", j+1, got[j], want[j])
				}
			}
		})
	}
}

// TestDoczSchema_ConfigKeysAreTheStructs holds schema/config.hcl to
// config.Config: every yaml key the structs decode, with its type, in the
// structs' order, and no key the structs do not have.
func TestDoczSchema_ConfigKeysAreTheStructs(t *testing.T) {
	t.Parallel()

	cfg := doczSchema(t).Config
	if cfg == nil {
		t.Fatal("the schema has no config block")
	}

	want := structKeys(t, reflect.TypeFor[config.Config](), "")
	got := flatKeys(cfg.Keys, "")

	if !slices.Equal(got, want) {
		t.Errorf("config keys differ from config.Config:\nschema: %s\nstruct: %s",
			strings.Join(got, "\n        "), strings.Join(want, "\n        "))
	}
}

// flatKeys lists a tree of keys as "path type" lines, depth-first.
func flatKeys(keys []Key, prefix string) []string {
	out := make([]string, 0, len(keys))

	for i := range keys {
		path := prefix + keys[i].Name
		out = append(out, path+" "+keys[i].Type)
		out = append(out, flatKeys(keys[i].Keys, path+".")...)
	}

	return out
}

// structKeys lists a struct's yaml keys the same way, reading each field's
// Go type as the key type the schema would give it.
func structKeys(t *testing.T, typ reflect.Type, prefix string) []string {
	t.Helper()

	var out []string

	for i := range typ.NumField() {
		field := typ.Field(i)

		name, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if !field.IsExported() || name == "" || name == "-" {
			continue
		}

		path := prefix + name

		switch ft := field.Type; ft.Kind() {
		case reflect.String:
			out = append(out, path+" "+keyString)
		case reflect.Bool:
			out = append(out, path+" "+keyBool)
		case reflect.Int:
			out = append(out, path+" "+keyInt)
		case reflect.Slice:
			if ft.Elem().Kind() != reflect.String {
				t.Fatalf("%s is a list of %s, which the schema has no type for", path, ft.Elem())
			}

			out = append(out, path+" "+keyStrings)
		case reflect.Struct:
			out = append(out, path+" "+keyObject)
			out = append(out, structKeys(t, ft, path+".")...)
		case reflect.Map:
			if ft.Elem().Kind() == reflect.String {
				out = append(out, path+" "+keyStringMap)

				continue
			}

			out = append(out, path+" "+keyMap)
			out = append(out, structKeys(t, ft.Elem(), path+".")...)
		default:
			t.Fatalf("%s is a %s, which the schema has no type for", path, ft)
		}
	}

	return out
}

// configSchema compiles the generated JSON Schema for .docz.yaml.
func configSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(apischema.Config()))
	if err != nil {
		t.Fatal(err)
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource("docz-config.schema.json", doc); err != nil {
		t.Fatal(err)
	}

	compiled, err := c.Compile("docz-config.schema.json")
	if err != nil {
		t.Fatal(err)
	}

	return compiled
}

// validateConfig checks a .docz.yaml's bytes against the schema.
func validateConfig(t *testing.T, compiled *jsonschema.Schema, name string, data []byte) {
	t.Helper()

	var inst any
	if err := yaml.Unmarshal(data, &inst); err != nil {
		t.Fatalf("%s is not YAML: %v", name, err)
	}

	if err := compiled.Validate(inst); err != nil {
		t.Errorf("%s does not validate:\n%v", name, err)
	}
}

// TestDoczSchema_ConfigSchemaAcceptsWhatInitWrites holds the generated
// JSON Schema to the configuration docz init writes.
func TestDoczSchema_ConfigSchemaAcceptsWhatInitWrites(t *testing.T) {
	t.Parallel()

	body, err := doctemplate.DefaultConfigYAML()
	if err != nil {
		t.Fatal(err)
	}

	validateConfig(t, configSchema(t), "docz init's config", []byte(body))
}

// TestDoczSchema_ConfigSchemaAcceptsTheParityFixtures holds it to every
// parity fixture's configuration, the legacy one with its plan block
// included, and to this repository's own.
func TestDoczSchema_ConfigSchemaAcceptsTheParityFixtures(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")

	paths, err := filepath.Glob(filepath.Join(root, "test", "parity", "fixtures", "*", ".docz.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	if len(paths) == 0 {
		t.Fatal("no parity fixture has a .docz.yaml")
	}

	paths = append(paths, filepath.Join(root, ".docz.yaml"))
	compiled := configSchema(t)

	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}

		validateConfig(t, compiled, p, data)
	}
}

// TestDoczSchema_ConfigSchemaRefusesAnUnknownKey is the other direction: a
// key the tree does not hold fails, at the top and under a type.
func TestDoczSchema_ConfigSchemaRefusesAnUnknownKey(t *testing.T) {
	t.Parallel()

	compiled := configSchema(t)

	for _, body := range []string{
		"docs_dir: docs\ntypes: {}\ntypez: {}\n",
		"docs_dir: docs\ntypes:\n  rfc:\n    enbled: true\n",
		"types: {}\n",
	} {
		var inst any
		if err := yaml.Unmarshal([]byte(body), &inst); err != nil {
			t.Fatal(err)
		}

		if err := compiled.Validate(inst); err == nil {
			t.Errorf("the schema accepted:\n%s", body)
		}
	}
}
